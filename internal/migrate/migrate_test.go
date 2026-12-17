package migrate_test

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"testing"
	"time"

	"dash/db/legacy"
	"dash/db/migrations"
	"dash/internal/migrate"
	"dash/internal/notify"
	trafficstore "dash/internal/store/traffic"
	pgtest "dash/internal/testutil/postgres"

	kitmigration "github.com/Ithildur/EiluneKit/postgres/migration"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TestIntegrationNotificationMigrationRemovesDeletedChannelRefs(t *testing.T) {
	db, keyPath := pgtest.NewDBAt(t, 10)

	var activeID int64
	if err := db.Raw(`
		INSERT INTO notify_channels (name, type, config, enabled, is_deleted)
		VALUES ('active', 'webhook', '{}'::jsonb, TRUE, FALSE)
		RETURNING id
	`).Scan(&activeID).Error; err != nil {
		t.Fatalf("create active notification channel: %v", err)
	}
	var deletedID int64
	if err := db.Raw(`
		INSERT INTO notify_channels (name, type, config, enabled, is_deleted)
		VALUES ('deleted', 'webhook', '{}'::jsonb, TRUE, TRUE)
		RETURNING id
	`).Scan(&deletedID).Error; err != nil {
		t.Fatalf("create deleted notification channel: %v", err)
	}
	missingID := deletedID + 1_000_000
	if err := db.Exec(`
		INSERT INTO alert_settings (scope, enabled, channel_ids)
		VALUES ('global', TRUE, jsonb_build_array(?::bigint, ?::bigint, ?::bigint))
		ON CONFLICT (scope) DO UPDATE SET channel_ids = EXCLUDED.channel_ids
	`, activeID, deletedID, missingID).Error; err != nil {
		t.Fatalf("create legacy alert settings: %v", err)
	}
	var before string
	if err := db.Raw("SELECT channel_ids::text FROM alert_settings WHERE scope = 'global'").Scan(&before).Error; err != nil {
		t.Fatalf("load legacy alert settings: %v", err)
	}
	var activeRefs int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM alert_settings AS settings
		CROSS JOIN LATERAL jsonb_array_elements(settings.channel_ids) AS ref(value)
		JOIN notify_channels AS channel
		  ON to_jsonb(channel.id) = ref.value
		 AND channel.is_deleted = FALSE
		WHERE settings.scope = 'global'
	`).Scan(&activeRefs).Error; err != nil {
		t.Fatalf("count legacy active channel refs: %v", err)
	}
	if activeRefs != 1 {
		t.Fatalf("legacy channel ids = %s with %d active refs, want one", before, activeRefs)
	}
	upgradeLegacy(t, db, keyPath)

	var raw string
	if err := db.Raw("SELECT channel_ids::text FROM alert_settings WHERE scope = 'global'").Scan(&raw).Error; err != nil {
		t.Fatalf("load migrated alert settings: %v", err)
	}
	var ids []int64
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		t.Fatalf("decode migrated channel ids: %v", err)
	}
	if len(ids) != 1 || ids[0] != activeID {
		t.Fatalf("migrated channel ids = %v, want [%d]", ids, activeID)
	}
}

func TestIntegrationTrafficCycleMigrationPreservesEffectiveNodeCycles(t *testing.T) {
	ctx := context.Background()
	db, keyPath := pgtest.NewDBAt(t, 10)

	if err := db.Exec(`
		ALTER TABLE traffic_settings
		    DROP CONSTRAINT IF EXISTS chk_traffic_settings_fixed_cycle;
		ALTER TABLE servers
		    DROP CONSTRAINT IF EXISTS chk_servers_traffic_cycle_mode,
		    ALTER COLUMN traffic_cycle_mode SET DEFAULT 'default';
		ALTER TABLE servers
		    ADD CONSTRAINT chk_servers_traffic_cycle_mode
		    CHECK (traffic_cycle_mode IN ('default', 'calendar_month', 'whmcs_compatible', 'clamp_to_month_end'));

		UPDATE traffic_settings
		SET cycle_mode = 'clamp_to_month_end',
		    billing_start_day = 20,
		    billing_anchor_date = '',
		    billing_timezone = 'UTC'
		WHERE id = 1;

		INSERT INTO servers (
		    name,
		    hostname,
		    secret,
		    traffic_cycle_mode,
		    traffic_billing_start_day,
		    traffic_billing_anchor_date,
		    traffic_billing_timezone
		)
		VALUES
		    ('legacy-default', 'legacy-default', 'legacy-default-secret', 'default', 1, '', ''),
		    ('explicit', 'explicit', 'explicit-secret', 'whmcs_compatible', 30, '2026-01-30', 'Asia/Hong_Kong');
	`).Error; err != nil {
		t.Fatalf("seed legacy traffic cycles: %v", err)
	}
	upgradeLegacy(t, db, keyPath)

	type cycleRow struct {
		Mode     string `gorm:"column:traffic_cycle_mode"`
		Day      int    `gorm:"column:traffic_billing_start_day"`
		Anchor   string `gorm:"column:traffic_billing_anchor_date"`
		Timezone string `gorm:"column:traffic_billing_timezone"`
	}
	var inherited cycleRow
	if err := db.Raw(`
		SELECT traffic_cycle_mode,
		       traffic_billing_start_day,
		       traffic_billing_anchor_date,
		       traffic_billing_timezone
		FROM servers
		WHERE secret = 'legacy-default-secret'
	`).Scan(&inherited).Error; err != nil {
		t.Fatalf("load migrated legacy cycle: %v", err)
	}
	if inherited.Mode != "clamp_to_month_end" || inherited.Day != 20 || inherited.Anchor != "" || inherited.Timezone != "UTC" {
		t.Fatalf("legacy cycle = %#v, want inherited clamp day 20 UTC", inherited)
	}

	var explicit cycleRow
	if err := db.Raw(`
		SELECT traffic_cycle_mode,
		       traffic_billing_start_day,
		       traffic_billing_anchor_date,
		       traffic_billing_timezone
		FROM servers
		WHERE secret = 'explicit-secret'
	`).Scan(&explicit).Error; err != nil {
		t.Fatalf("load explicit cycle: %v", err)
	}
	if explicit.Mode != "whmcs_compatible" || explicit.Day != 30 ||
		explicit.Anchor != "2026-01-30" || explicit.Timezone != "Asia/Hong_Kong" {
		t.Fatalf("explicit cycle = %#v, want unchanged WHMCS cycle", explicit)
	}

	global, err := trafficstore.New(db).GetSettings(ctx)
	if err != nil {
		t.Fatalf("load migrated global settings: %v", err)
	}
	if global.CycleMode != trafficstore.CycleCalendarMonth || global.BillingStartDay != 1 ||
		global.BillingAnchorDate != "" || global.BillingTimezone != "" {
		t.Fatalf("global compatibility cycle = %#v, want fixed calendar month", global)
	}

	var created cycleRow
	if err := db.Raw(`
		INSERT INTO servers (name, hostname, secret)
		VALUES ('new-default', 'new-default', 'new-default-secret')
		RETURNING traffic_cycle_mode,
		          traffic_billing_start_day,
		          traffic_billing_anchor_date,
		          traffic_billing_timezone
	`).Scan(&created).Error; err != nil {
		t.Fatalf("create node with new default cycle: %v", err)
	}
	if created.Mode != "calendar_month" || created.Day != 1 || created.Anchor != "" || created.Timezone != "" {
		t.Fatalf("new node cycle = %#v, want explicit calendar month", created)
	}

	var repairCount int64
	if err := db.Raw("SELECT COUNT(*) FROM traffic_usage_repairs").Scan(&repairCount).Error; err != nil {
		t.Fatalf("count migration repairs: %v", err)
	}
	if repairCount != 0 {
		t.Fatalf("migration repair rows = %d, want 0", repairCount)
	}
}

func TestIntegrationReleaseMigrationWidensNaturalObservationFields(t *testing.T) {
	db, keyPath := pgtest.NewDBAt(t, 10)

	if err := db.Exec(`
		INSERT INTO servers (name, hostname, secret)
		VALUES ('legacy-storage', 'legacy-storage', 'legacy-storage-secret');

		INSERT INTO disk_metrics (server_id, name, ref, path, collected_at)
		SELECT id, 'disk', 'disk:disk', '/dev/disk', now() - INTERVAL '2 days'
		FROM servers
		WHERE secret = 'legacy-storage-secret';

		INSERT INTO disk_physical_metrics (server_id, name, ref, path, collected_at, temp_c)
		SELECT id, 'disk', 'disk:disk', '/dev/disk', now() - INTERVAL '2 days', 40
		FROM servers
		WHERE secret = 'legacy-storage-secret';

		INSERT INTO disk_usage_metrics (server_id, name, ref, mountpoint, path, collected_at)
		SELECT id, 'disk', 'disk:disk', '/data', '/dev/disk', now() - INTERVAL '2 days'
		FROM servers
		WHERE secret = 'legacy-storage-secret';

		SELECT compress_chunk(chunk, true)
		FROM show_chunks('disk_metrics') AS chunk;
		SELECT compress_chunk(chunk, true)
		FROM show_chunks('disk_physical_metrics') AS chunk;
		SELECT compress_chunk(chunk, true)
		FROM show_chunks('disk_usage_metrics') AS chunk;
	`).Error; err != nil {
		t.Fatalf("seed legacy observation rows: %v", err)
	}
	upgradeLegacy(t, db, keyPath)

	type columnType struct {
		Name string `gorm:"column:name"`
		Kind string `gorm:"column:kind"`
	}
	var columns []columnType
	if err := db.Raw(`
		SELECT table_name || '.' || column_name AS name,
		       CASE
		           WHEN character_maximum_length IS NULL THEN data_type
		           ELSE data_type || '(' || character_maximum_length::text || ')'
		       END AS kind
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND (table_name, column_name) IN (
		      ('servers', 'name'),
		      ('servers', 'hostname'),
		      ('servers', 'platform_version'),
		      ('servers', 'kernel_version'),
		      ('servers', 'cpu_model'),
		      ('servers', 'cpu_vendor'),
		      ('servers', 'root_path'),
		      ('disk_metrics', 'name'),
		      ('disk_metrics', 'ref'),
		      ('disk_metrics', 'path'),
		      ('disk_metrics_15m', 'name'),
		      ('disk_metrics_15m', 'ref'),
		      ('disk_metrics_1h', 'name'),
		      ('disk_metrics_1h', 'ref'),
		      ('disk_physical_metrics', 'name'),
		      ('disk_physical_metrics', 'ref'),
		      ('disk_physical_metrics', 'path'),
		      ('disk_usage_metrics', 'name'),
		      ('disk_usage_metrics', 'ref'),
		      ('disk_usage_metrics', 'mountpoint'),
		      ('disk_usage_metrics', 'path'),
		      ('disk_usage_metrics_15m', 'name'),
		      ('disk_usage_metrics_15m', 'ref'),
		      ('disk_usage_metrics_15m', 'mountpoint'),
		      ('disk_usage_metrics_1h', 'name'),
		      ('disk_usage_metrics_1h', 'ref'),
		      ('disk_usage_metrics_1h', 'mountpoint'),
		      ('server_current_disk_metrics', 'name'),
		      ('server_current_disk_metrics', 'ref'),
		      ('server_current_disk_metrics', 'path'),
		      ('server_current_disk_usage_metrics', 'name'),
		      ('server_current_disk_usage_metrics', 'ref'),
		      ('server_current_disk_usage_metrics', 'mountpoint'),
		      ('server_current_disk_usage_metrics', 'path')
		  )
	`).Scan(&columns).Error; err != nil {
		t.Fatalf("load observation field types: %v", err)
	}
	got := make(map[string]string, len(columns))
	for _, column := range columns {
		got[column.Name] = column.Kind
	}
	want := map[string]string{
		"servers.name":                                 "character varying(255)",
		"servers.hostname":                             "character varying(255)",
		"servers.platform_version":                     "character varying(255)",
		"servers.kernel_version":                       "character varying(255)",
		"servers.cpu_model":                            "text",
		"servers.cpu_vendor":                           "text",
		"servers.root_path":                            "text",
		"disk_metrics.name":                            "character varying(255)",
		"disk_metrics.ref":                             "character varying(320)",
		"disk_metrics.path":                            "text",
		"disk_metrics_15m.name":                        "character varying(255)",
		"disk_metrics_15m.ref":                         "character varying(320)",
		"disk_metrics_1h.name":                         "character varying(255)",
		"disk_metrics_1h.ref":                          "character varying(320)",
		"disk_physical_metrics.name":                   "character varying(255)",
		"disk_physical_metrics.ref":                    "character varying(320)",
		"disk_physical_metrics.path":                   "text",
		"disk_usage_metrics.name":                      "character varying(255)",
		"disk_usage_metrics.ref":                       "character varying(320)",
		"disk_usage_metrics.mountpoint":                "text",
		"disk_usage_metrics.path":                      "text",
		"disk_usage_metrics_15m.name":                  "character varying(255)",
		"disk_usage_metrics_15m.ref":                   "character varying(320)",
		"disk_usage_metrics_15m.mountpoint":            "text",
		"disk_usage_metrics_1h.name":                   "character varying(255)",
		"disk_usage_metrics_1h.ref":                    "character varying(320)",
		"disk_usage_metrics_1h.mountpoint":             "text",
		"server_current_disk_metrics.name":             "character varying(255)",
		"server_current_disk_metrics.ref":              "character varying(320)",
		"server_current_disk_metrics.path":             "text",
		"server_current_disk_usage_metrics.name":       "character varying(255)",
		"server_current_disk_usage_metrics.ref":        "character varying(320)",
		"server_current_disk_usage_metrics.mountpoint": "text",
		"server_current_disk_usage_metrics.path":       "text",
	}
	for name, kind := range want {
		if got[name] != kind {
			t.Errorf("%s type = %q, want %q", name, got[name], kind)
		}
	}

	var realtimeCount int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM timescaledb_information.continuous_aggregates
		WHERE view_name IN (
		    'disk_metrics_15m',
		    'disk_metrics_1h',
		    'disk_usage_metrics_15m',
		    'disk_usage_metrics_1h'
		)
		  AND materialized_only = FALSE
	`).Scan(&realtimeCount).Error; err != nil {
		t.Fatalf("count real-time disk aggregates: %v", err)
	}
	if realtimeCount != 4 {
		t.Fatalf("real-time disk aggregates = %d, want 4", realtimeCount)
	}

	var preserved int64
	if err := db.Raw(`
		SELECT
		    (SELECT COUNT(*) FROM disk_metrics WHERE name = 'disk')
		  + (SELECT COUNT(*) FROM disk_physical_metrics WHERE name = 'disk')
		  + (SELECT COUNT(*) FROM disk_usage_metrics WHERE name = 'disk')
	`).Scan(&preserved).Error; err != nil {
		t.Fatalf("count preserved disk rows: %v", err)
	}
	if preserved != 3 {
		t.Fatalf("preserved disk rows = %d, want 3", preserved)
	}
}

func TestIntegrationNodeOnlineMigration(t *testing.T) {
	ctx := t.Context()
	db, keyPath := pgtest.NewDBAt(t, 13)
	var serverID int64
	if err := db.Raw(`
		INSERT INTO servers (name, hostname, secret)
		VALUES ('online-history', 'online-history', 'online-history-secret')
		RETURNING id
	`).Scan(&serverID).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := kitmigration.Run(ctx, migrationConfig(t, db, keyPath)); err != nil {
		t.Fatalf("upgrade online schema: %v", err)
	}

	minute := time.Now().UTC().Truncate(time.Minute)
	if err := db.Exec(`
		INSERT INTO node_online (server_id, minute, online_ms, observed_ms)
		VALUES (?, ?, 60000, 60000), (?, ?, 0, 60000), (?, ?, 60000, 60000), (?, ?, 0, 60000)
	`, serverID, minute, serverID, minute.Add(-time.Minute), serverID, minute.Add(-45*24*time.Hour), serverID, minute.Add(-48*24*time.Hour)).Error; err != nil {
		t.Fatalf("write online history for existing node: %v", err)
	}
	for _, tc := range []struct {
		name string
		at   time.Time
		code string
	}{
		{"duplicate minute", minute, "23505"},
		{"unaligned minute", minute.Add(time.Second), "23514"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Exec("INSERT INTO node_online (server_id, minute, online_ms, observed_ms) VALUES (?, ?, 60000, 60000)", serverID, tc.at).Error
			if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.Code != tc.code {
				t.Fatalf("write error = %v, want SQLSTATE %s", err, tc.code)
			}
		})
	}

	var jobID int
	if err := db.Raw(`
		SELECT job.job_id
		FROM timescaledb_information.jobs job
		JOIN timescaledb_information.dimensions dimension
		  ON dimension.hypertable_schema = job.hypertable_schema
		 AND dimension.hypertable_name = job.hypertable_name
		WHERE job.hypertable_schema = current_schema()
		  AND job.hypertable_name = 'node_online'
		  AND job.proc_name = 'policy_retention'
		  AND (job.config->>'drop_after')::interval = INTERVAL '46 days'
		  AND dimension.time_interval = INTERVAL '1 day'
	`).Scan(&jobID).Error; err != nil || jobID == 0 {
		t.Fatalf("daily chunks and 46-day retention: job %d, error %v", jobID, err)
	}
	if err := db.Exec("CALL run_job(?)", jobID).Error; err != nil {
		t.Fatalf("run online retention: %v", err)
	}
	var retained struct {
		Total  int64
		Online int64
		Old    int64
	}
	if err := db.Raw(`
		SELECT count(*) AS total,
		       sum(online_ms) AS online,
		       count(*) FILTER (WHERE minute < ?) AS old
		FROM node_online
	`, minute.Add(-46*24*time.Hour)).Scan(&retained).Error; err != nil {
		t.Fatal(err)
	}
	if retained.Total != 3 || retained.Online != 120000 || retained.Old != 0 {
		t.Fatalf("retained history = %+v, want recent samples and the 45-day-old sample within retention", retained)
	}

	t.Run("sampling and reapplication", func(t *testing.T) {
		body, err := fs.ReadFile(migrations.Files(), "0014_uptime.sql")
		if err != nil {
			t.Fatal(err)
		}
		// Reapplication preserves recorded durations and edited settings.
		if err := db.Exec(`
			SELECT delete_job(job_id) FROM timescaledb_information.jobs WHERE proc_name = 'sample_node_online';
			DROP PROCEDURE sample_node_online(INTEGER, JSONB);
			UPDATE system_settings SET uptime_warning_sla = 99.9;
		`).Error; err != nil {
			t.Fatal(err)
		}
		if err := migrate.SyncOnlineJob(ctx, db, 90*time.Second, time.UTC); err == nil {
			t.Fatal("missing sampling job was accepted")
		}
		for range 2 {
			if err := db.Transaction(func(tx *gorm.DB) error { return tx.Exec(string(body)).Error }); err != nil {
				t.Fatalf("reapply uptime migration: %v", err)
			}
		}
		var sampling struct {
			ID    int
			Count int
		}
		if err := db.Raw(`
			SELECT min(job_id) AS id, count(*) AS count FROM timescaledb_information.jobs
			WHERE proc_schema = current_schema() AND proc_name = 'sample_node_online'
			  AND schedule_interval = INTERVAL '1 minute' AND fixed_schedule
		  AND initial_start = date_trunc('minute', initial_start) + INTERVAL '6 seconds'
		`).Scan(&sampling).Error; err != nil || sampling.Count != 1 {
			t.Fatalf("minute sampling schedule = %+v, error %v", sampling, err)
		}
		// Prevent the background worker from racing the controlled observations.
		if err := db.Exec("SELECT alter_job(?, scheduled => false)", sampling.ID).Error; err != nil {
			t.Fatal(err)
		}
		if err := migrate.SyncOnlineJob(ctx, db, 14*time.Second, time.UTC); err != nil {
			t.Fatal(err)
		}
		var hourlyJobs int
		if err := db.Raw(`
			SELECT count(*) FROM timescaledb_information.jobs j
			WHERE j.hypertable_name = 'node_online_1h' AND j.hypertable_schema = current_schema()
			 AND j.proc_name = 'policy_refresh_continuous_aggregate'
			 AND j.schedule_interval = INTERVAL '1 hour' AND j.fixed_schedule
		 AND j.initial_start = date_trunc('hour', j.initial_start) + INTERVAL '10 seconds'
			 AND (j.config->>'end_offset')::interval = INTERVAL '1 hour'
		`).Scan(&hourlyJobs).Error; err != nil || hourlyJobs != 1 {
			t.Fatalf("hourly refresh schedule: jobs %d, error %v", hourlyJobs, err)
		}
		// A fresh PostgreSQL deliberately leaves the restart minute unknown.
		// Start the fixture transaction only once its previous minute is observable.
		var readyAt time.Time
		if err := db.Raw("SELECT date_trunc('minute', pg_postmaster_start_time()) + INTERVAL '2 minutes'").Scan(&readyAt).Error; err != nil {
			t.Fatal(err)
		}
		if delay := time.Until(readyAt); delay > 0 {
			t.Logf("waiting %s for the first complete minute after PostgreSQL startup", delay)
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(`
				INSERT INTO servers (name, hostname, secret, is_deleted)
				VALUES ('sample-live', 'sample-live', 'sample-live', false),
				       ('sample-gap', 'sample-gap', 'sample-gap', false),
				       ('sample-offline', 'sample-offline', 'sample-offline', false),
				       ('sample-first', 'sample-first', 'sample-first', false),
				       ('sample-boundary', 'sample-boundary', 'sample-boundary', false),
				       ('sample-current', 'sample-current', 'sample-current', false),
				       ('sample-deleted', 'sample-deleted', 'sample-deleted', true),
				       ('sample-new', 'sample-new', 'sample-new', false);
				INSERT INTO server_current_metrics (server_id, collected_at, reported_at, created_at)
				SELECT id, now() - INTERVAL '50 days', now() - INTERVAL '50 days',
				    CASE name
				    WHEN 'sample-first' THEN date_trunc('minute',now()) - INTERVAL '29.5 seconds'
				    WHEN 'sample-current' THEN date_trunc('minute',now())
				    ELSE now() - INTERVAL '50 days' END
				FROM servers WHERE name LIKE 'sample-%' AND name <> 'sample-new';
				INSERT INTO server_metrics(server_id,collected_at)
				SELECT id,ts FROM servers CROSS JOIN generate_series(
				    date_trunc('minute',now())-INTERVAL '1 minute 14 seconds',
				    date_trunc('minute',now())-INTERVAL '1 second', INTERVAL '3 seconds') ts
				WHERE name IN ('sample-live','sample-gap');
				DELETE FROM server_metrics WHERE server_id=(SELECT id FROM servers WHERE name='sample-gap')
				  AND collected_at>date_trunc('minute',now())-INTERVAL '56 seconds'
				  AND collected_at<date_trunc('minute',now())-INTERVAL '11 seconds';
				INSERT INTO server_metrics(server_id,collected_at)
				SELECT id,ts FROM servers CROSS JOIN generate_series(
				    date_trunc('minute',now())-INTERVAL '29.5 seconds',
				    date_trunc('minute',now())-INTERVAL '1 second', INTERVAL '3 seconds') ts
				WHERE name='sample-first';
				INSERT INTO server_metrics(server_id,collected_at)
				SELECT id,date_trunc('minute',now())-INTERVAL '70 seconds'
				FROM servers WHERE name='sample-boundary';
			`).Error; err != nil {
				return err
			}
			check := func(gapMS int64) error {
				var rows []struct {
					Name                 string
					OnlineMS, ObservedMS int64
				}
				if err := tx.Raw(`
					SELECT s.name, o.online_ms, o.observed_ms
					FROM node_online o JOIN servers s ON s.id = o.server_id
					WHERE s.name LIKE 'sample-%'
				`).Scan(&rows).Error; err != nil {
					return err
				}
				want := map[string][2]int64{"sample-live": {60000, 60000}, "sample-gap": {gapMS, 60000}, "sample-offline": {0, 60000}, "sample-first": {29500, 29500}, "sample-boundary": {4000, 60000}}
				if len(rows) != len(want) {
					t.Errorf("duration rows: %+v", rows)
				}
				for _, row := range rows {
					if expected, ok := want[row.Name]; !ok || [2]int64{row.OnlineMS, row.ObservedMS} != expected {
						t.Errorf("duration: %+v, want %v", row, expected)
					}
				}
				return nil
			}
			if err := tx.Exec("CALL run_job(?)", sampling.ID).Error; err != nil {
				return err
			}
			if err := check(29000); err != nil {
				return err
			}
			// A report committed after the first read is incorporated by a retry.
			if err := tx.Exec(`INSERT INTO server_metrics(server_id,collected_at)
				SELECT id,date_trunc('minute',now())-INTERVAL '35 seconds' FROM servers WHERE name='sample-gap'`).Error; err != nil {
				return err
			}
			if err := tx.Exec("CALL run_job(?)", sampling.ID).Error; err != nil {
				return err
			}
			if err := check(43000); err != nil {
				return err
			}
			if err := tx.Exec("CALL run_job(?)", sampling.ID).Error; err != nil {
				return err
			}
			if err := check(43000); err != nil {
				return err
			}
			if err := tx.Exec(`
				WITH sampled AS (
					DELETE FROM node_online
					WHERE minute = date_trunc('minute', now()) - INTERVAL '1 minute'
					  AND server_id IN (SELECT id FROM servers WHERE name LIKE 'sample-%')
					RETURNING server_id, minute, online_ms, observed_ms
				)
				INSERT INTO node_online (server_id, minute, online_ms, observed_ms)
				SELECT server_id, minute - INTERVAL '2 minutes', online_ms, observed_ms FROM sampled;
				UPDATE servers SET is_deleted = true WHERE name = 'sample-live';
			`).Error; err != nil {
				return err
			}
			if err := tx.Exec("CALL run_job(?)", sampling.ID).Error; err != nil {
				return err
			}
			// Deleted nodes keep old durations but receive no new row; skipped
			// minutes remain absent, rather than being filled as online/offline.
			var final struct{ Total, Deleted, Skipped int64 }
			if err := tx.Raw(`SELECT count(*) AS total,
			 count(*) FILTER(WHERE s.is_deleted) AS deleted,
			 count(*) FILTER(WHERE minute=date_trunc('minute',now())-INTERVAL '2 minutes') AS skipped
			 FROM node_online o JOIN servers s ON s.id=o.server_id WHERE s.name LIKE 'sample-%'`).Scan(&final).Error; err != nil {
				return err
			}
			if final.Total != 9 || final.Deleted != 1 || final.Skipped != 0 {
				t.Errorf("window lifecycle: %+v", final)
			}
			return nil
		}); err != nil {
			t.Fatalf("sample node state: %v", err)
		}
		var warning float64
		if err := db.Raw("SELECT uptime_warning_sla FROM system_settings").Scan(&warning).Error; err != nil || warning != 99.9 {
			t.Fatalf("reapplication changed settings: warning %v, error %v", warning, err)
		}
		var original int64
		if err := db.Raw("SELECT count(*) FROM node_online WHERE server_id = ?", serverID).Scan(&original).Error; err != nil || original != 3 {
			t.Fatalf("reapplication changed existing history: count %d, error %v", original, err)
		}
	})
}

func TestIntegrationVMSettingsMigration(t *testing.T) {
	db, keyPath := pgtest.NewDBAt(t, 14)
	var serverID int64
	if err := db.Raw(`INSERT INTO servers (name, hostname, secret)
		VALUES ('existing-pve', 'existing-pve', 'existing-pve-secret') RETURNING id`).Scan(&serverID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`
		INSERT INTO alert_settings (scope, enabled, channel_ids) VALUES ('global', FALSE, '[]');
		UPDATE traffic_settings SET usage_mode = 'billing', direction_mode = 'both' WHERE id = 1;
		UPDATE servers SET traffic_cycle_mode = 'clamp_to_month_end', traffic_billing_start_day = 20 WHERE id = ?;
		INSERT INTO alert_control_tasks (task_type, dedupe_key, status)
		VALUES ('full_reconcile', 'upgrade-task', 'pending'), ('full_reconcile', 'upgrade-task', 'failed');
	`, serverID).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := kitmigration.Run(t.Context(), migrationConfig(t, db, keyPath)); err != nil {
		t.Fatal(err)
	}
	var node struct {
		Name          string
		Secret        string
		CPU           int
		Memory        int
		MemoryEnabled bool
	}
	if err := db.Table("servers").Select("name, secret, vm_cpu_threshold AS cpu, vm_memory_threshold AS memory, vm_memory_enabled AS memory_enabled").Where("id = ?", serverID).Take(&node).Error; err != nil {
		t.Fatal(err)
	}
	if node.Name != "existing-pve" || node.Secret != "existing-pve-secret" || node.CPU != 80 || node.Memory != 90 || node.MemoryEnabled {
		t.Fatalf("existing node changed or received incorrect VM defaults: %+v", node)
	}
	var settings struct{ PVEGuestVisible bool }
	if err := db.Table("system_settings").Select("pve_guest_visible").Where("id = 1").Take(&settings).Error; err != nil {
		t.Fatal(err)
	}
	if settings.PVEGuestVisible {
		t.Fatal("upgrade enabled guest access to VMs")
	}
	var enabled bool
	if err := db.Table("alert_settings").Select("enabled").Where("scope = 'global'").Scan(&enabled).Error; err != nil || enabled {
		t.Fatalf("upgrade reset alert configuration: enabled=%v, error=%v", enabled, err)
	}
	global, err := trafficstore.New(db).GetSettings(t.Context())
	if err != nil || global.UsageMode != trafficstore.UsageBilling || global.DirectionMode != trafficstore.DirectionBoth ||
		global.CycleMode != trafficstore.CycleCalendarMonth || global.BillingStartDay != 1 {
		t.Fatalf("upgrade changed global settings or compatibility response: %+v, %v", global, err)
	}
	var cycle struct {
		Mode string
		Day  int
	}
	if err := db.Table("servers").Select("traffic_cycle_mode AS mode, traffic_billing_start_day AS day").Where("id = ?", serverID).Take(&cycle).Error; err != nil || cycle.Mode != "clamp_to_month_end" || cycle.Day != 20 {
		t.Fatalf("upgrade changed node cycle: %+v, %v", cycle, err)
	}
	var tasks int64
	if err := db.Table("alert_control_tasks").Where("dedupe_key = 'upgrade-task'").Count(&tasks).Error; err != nil || tasks != 2 {
		t.Fatalf("upgrade changed task history: count=%d, error=%v", tasks, err)
	}
}

func TestIntegrationPVEGuestNamesUpgrade(t *testing.T) {
	db, keyPath := pgtest.NewDBAt(t, 15)
	if err := db.Exec("UPDATE system_settings SET pve_guest_visible = true WHERE id = 1").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := kitmigration.Run(t.Context(), migrationConfig(t, db, keyPath)); err != nil {
		t.Fatal(err)
	}
	var settings struct {
		PVEGuestVisible      bool
		PVEGuestNamesVisible bool
	}
	if err := db.Table("system_settings").Select("pve_guest_visible, pve_guest_names_visible").Where("id = 1").Take(&settings).Error; err != nil {
		t.Fatal(err)
	}
	if !settings.PVEGuestVisible || settings.PVEGuestNamesVisible {
		t.Fatalf("upgrade changed guest access or exposed VM names: %+v", settings)
	}
}

func TestIntegrationSchemaVersionGuard(t *testing.T) {
	ctx := t.Context()
	db, keyPath := pgtest.NewDBAt(t, migrations.BaselineVersion)
	cfg := migrationConfig(t, db, keyPath)
	var versions string
	if err := db.Raw("SELECT string_agg(version_id::text, ',' ORDER BY version_id) FROM goose_db_version WHERE version_id > 0").Scan(&versions).Error; err != nil {
		t.Fatal(err)
	}
	if versions != "13" {
		t.Fatalf("fresh migration history = %q, want only 13", versions)
	}
	if _, err := notify.LoadConfigCipher(keyPath); err != nil {
		t.Fatalf("load fresh installation key: %v", err)
	}
	if err := legacy.Run(ctx, cfg.DB, keyPath); err == nil {
		t.Fatal("legacy tool accepted a baseline database")
	}
	if _, err := kitmigration.Run(ctx, cfg); err != nil {
		t.Fatalf("upgrade baseline: %v", err)
	}
	if err := kitmigration.RequireCurrent(ctx, migrationConfig(t, db, "")); err != nil {
		t.Fatalf("RequireCurrent(current) error = %v", err)
	}

	var target int64
	if err := db.Raw("SELECT max(version_id) FROM goose_db_version").Scan(&target).Error; err != nil {
		t.Fatalf("read schema version: %v", err)
	}
	if err := db.Exec("DELETE FROM goose_db_version WHERE version_id = ?", target).Error; err != nil {
		t.Fatalf("simulate older schema: %v", err)
	}
	if err := kitmigration.RequireCurrent(ctx, migrationConfig(t, db, "")); !errors.Is(err, kitmigration.ErrSchemaBehind) {
		t.Fatalf("RequireCurrent(behind) error = %v, want ErrSchemaBehind", err)
	}

	if err := db.Exec(
		"INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, true)",
		target+1,
	).Error; err != nil {
		t.Fatalf("simulate newer schema: %v", err)
	}
	if err := kitmigration.RequireCurrent(ctx, migrationConfig(t, db, "")); !errors.Is(err, kitmigration.ErrSchemaAhead) {
		t.Fatalf("RequireCurrent(ahead) error = %v, want ErrSchemaAhead", err)
	}
	if _, err := kitmigration.Run(ctx, migrationConfig(t, db, "")); !errors.Is(err, kitmigration.ErrSchemaAhead) {
		t.Fatalf("Run(ahead) error = %v, want ErrSchemaAhead", err)
	}
}

func upgradeLegacy(t testing.TB, db *gorm.DB, keyPath string) {
	t.Helper()
	cfg := migrationConfig(t, db, keyPath)
	if err := legacy.Run(t.Context(), cfg.DB, keyPath); err != nil {
		t.Fatalf("upgrade to 0013: %v", err)
	}
	if err := kitmigration.RequireCurrent(t.Context(), legacy.New(cfg.DB, keyPath)); err != nil {
		t.Fatalf("legacy upgrade did not stop at 0013: %v", err)
	}
	if _, err := kitmigration.Run(t.Context(), cfg); err != nil {
		t.Fatalf("upgrade from 0013: %v", err)
	}
}

func migrationConfig(t testing.TB, db *gorm.DB, keyPath string) kitmigration.Config {
	t.Helper()
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("extract sql.DB: %v", err)
	}
	return migrate.New(sqlDB, keyPath)
}
