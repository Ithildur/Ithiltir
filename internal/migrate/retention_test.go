package migrate_test

import (
	"testing"
	"time"

	"dash/db/legacy"
	"dash/internal/migrate"
	pgtest "dash/internal/testutil/postgres"

	kitmigration "github.com/Ithildur/EiluneKit/postgres/migration"
)

func TestIntegrationLegacyRawRetention(t *testing.T) {
	ctx := t.Context()
	db, keyPath := pgtest.NewDBAt(t, 12)
	cfg := migrationConfig(t, db, keyPath)
	if err := legacy.Run(ctx, cfg.DB, keyPath); err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		var total, configured int
		err := db.Raw(`SELECT count(*), count(DISTINCT hypertable_name) FILTER (
				WHERE scheduled AND (config->>'drop_after')::interval = interval '30 days')
			FROM timescaledb_information.jobs
			WHERE hypertable_schema = current_schema() AND proc_name = 'policy_retention'
			  AND hypertable_name IN ('server_metrics', 'disk_metrics', 'disk_usage_metrics', 'disk_physical_metrics')`).Row().Scan(&total, &configured)
		if err != nil {
			t.Fatal(err)
		}
		if total != want || configured != want {
			t.Fatalf("raw retention jobs = %d, configured for 30 days = %d, want %d", total, configured, want)
		}
	}
	check(0)
	if _, err := kitmigration.Run(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := migrate.SyncRetentionPolicies(ctx, db, 30, 45, 45); err != nil {
		t.Fatal(err)
	}
	check(4)
}

func TestIntegrationMetricsCompression(t *testing.T) {
	db, keyPath := pgtest.NewDBAt(t, 17)
	if _, err := kitmigration.Run(t.Context(), migrationConfig(t, db, keyPath)); err != nil {
		t.Fatal(err)
	}
	// Pause the scheduler before seeding old chunks so only run_job compresses them.
	var jobs []int
	if err := db.Raw(`SELECT (alter_job(job_id, scheduled => false)).job_id
		FROM timescaledb_information.jobs
		WHERE hypertable_schema = current_schema() AND hypertable_name IN ('nic_metrics', 'node_online')
		  AND proc_name = 'policy_compression' AND scheduled
		  AND (config->>'compress_after')::interval = INTERVAL '1 day'`).Scan(&jobs).Error; err != nil || len(jobs) != 2 {
		t.Fatalf("one-day compression jobs = %v, error = %v", jobs, err)
	}
	var id int64
	if err := db.Raw(`INSERT INTO servers (name, hostname, secret)
		VALUES ('compression', 'compression', 'compression-secret') RETURNING id`).Scan(&id).Error; err != nil {
		t.Fatal(err)
	}
	minute := time.Now().UTC().Truncate(time.Minute).Add(-72 * time.Hour)
	if err := db.Exec(`INSERT INTO nic_metrics (server_id, iface, collected_at) VALUES (?, 'eth0', ?)`, id, minute).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO node_online (server_id, minute, online_ms, observed_ms)
		VALUES (?, ?, 30000, 60000)`, id, minute).Error; err != nil {
		t.Fatal(err)
	}
	for _, jobID := range jobs {
		if err := db.Exec("CALL run_job(?)", jobID).Error; err != nil {
			t.Fatalf("run compression job %d: %v", jobID, err)
		}
	}
	for _, table := range []string{"nic_metrics", "node_online"} {
		var compressed bool
		if err := db.Raw(`SELECT is_compressed FROM timescaledb_information.chunks
			WHERE hypertable_schema = current_schema() AND hypertable_name = ?
			  AND range_start <= ? AND range_end > ?`, table, minute, minute).Row().Scan(&compressed); err != nil || !compressed {
			t.Fatalf("%s compressed = %v, error = %v", table, compressed, err)
		}
	}
}

func TestIntegrationRetentionPolicySyncPreservesJobs(t *testing.T) {
	db := pgtest.NewDB(t)
	type policy struct {
		JobID        int
		Scheduled    bool
		Schedule     string
		HypertableID int
		Days         int
	}
	read := func(table string) policy {
		t.Helper()
		var p policy
		if err := db.Raw(`SELECT job_id, scheduled, schedule_interval::text AS schedule,
			(config->>'hypertable_id')::int AS hypertable_id,
			extract(day FROM (config->>'drop_after')::interval)::int AS days
			FROM timescaledb_information.jobs
			WHERE hypertable_schema = current_schema() AND hypertable_name = ? AND proc_name = 'policy_retention'`, table).Scan(&p).Error; err != nil {
			t.Fatal(err)
		}
		return p
	}
	original := read("nic_metrics")
	if err := db.Exec("SELECT alter_job(?, scheduled => FALSE, schedule_interval => INTERVAL '2 days')", original.JobID).Error; err != nil {
		t.Fatal(err)
	}
	original = read("nic_metrics")
	if err := migrate.SyncRetentionPolicies(t.Context(), db, 8, 45, 45); err != nil {
		t.Fatal(err)
	}
	if got := read("nic_metrics"); got != original {
		t.Fatalf("unchanged policy was replaced: got %+v, want %+v", got, original)
	}
	if err := migrate.SyncRetentionPolicies(t.Context(), db, 6, 30, 20); err != nil {
		t.Fatal(err)
	}
	want := original
	want.Days = 30
	if got := read("nic_metrics"); got != want {
		t.Fatalf("updated policy lost job identity or configuration: got %+v, want %+v", got, want)
	}
	if read("server_metrics").Days != 6 || read("traffic_5m").Days != 20 {
		t.Fatal("raw metrics and traffic policies did not use their configured windows")
	}
	if err := db.Exec("SELECT remove_retention_policy('service_checks')").Error; err != nil {
		t.Fatal(err)
	}
	if err := migrate.SyncRetentionPolicies(t.Context(), db, 6, 30, 20); err != nil {
		t.Fatal(err)
	}
	if got := read("service_checks"); got.JobID == 0 || got.Days != 30 {
		t.Fatalf("missing policy was not recreated: %+v", got)
	}
}
