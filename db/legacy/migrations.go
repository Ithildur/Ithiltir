// Package legacy owns the pre-baseline upgrade path used by migrate-legacy.
package legacy

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"dash/db/migrations"

	kitmigration "github.com/Ithildur/EiluneKit/postgres/migration"
	"github.com/pressly/goose/v3"
)

//go:embed *.sql */*.sql
var files embed.FS

func readSQL(name string) string {
	body, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(body)
}

func New(db *sql.DB, notifyKeyPath string) kitmigration.Config {
	return kitmigration.Config{
		DB:         db,
		Migrations: files,
		LockID:     migrations.LockID,
		GoMigrations: []*goose.Migration{
			notificationAndTrafficState(notifyKeyPath),
			metricsHistory(),
		},
	}
}

// Run upgrades existing installations only. Never bootstrap an empty database
// with the historical schema or replay old migrations on a fresh baseline.
func Run(ctx context.Context, db *sql.DB, notifyKeyPath string) error {
	var version int64
	if err := db.QueryRowContext(ctx, "SELECT coalesce(max(version_id), 0) FROM goose_db_version WHERE is_applied").Scan(&version); err != nil {
		return fmt.Errorf("read existing schema version (use dash migrate for new installations): %w", err)
	}
	if version == 0 || version >= migrations.BaselineVersion {
		return fmt.Errorf("schema %04d does not require legacy migration, use dash migrate", version)
	}
	_, err := kitmigration.RunTo(ctx, New(db, notifyKeyPath), migrations.BaselineVersion)
	return err
}
