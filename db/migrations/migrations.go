package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"dash/internal/notify"

	"github.com/pressly/goose/v3"
)

const (
	BaselineVersion       = 13
	LockID          int64 = 749153421
)

//go:embed *.sql
var files embed.FS

//go:embed 0013_baseline/schema.sql
var baselineSQL string

// Files returns the incremental SQL migrations following the baseline.
func Files() fs.FS {
	return files
}

// Go registers the baseline at the same version as the last legacy migration.
func Go(notifyKeyPath string) []*goose.Migration {
	baseline := goose.NewGoMigration(BaselineVersion, &goose.GoFunc{
		RunTx: func(ctx context.Context, tx *sql.Tx) error {
			var version int64
			if err := tx.QueryRowContext(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version); err != nil {
				return fmt.Errorf("read schema version: %w", err)
			}
			if version != 0 {
				return fmt.Errorf("schema %04d requires tools/migrate-legacy first, then rerun dash migrate with the same DASH_HOME", version)
			}
			if _, err := tx.ExecContext(ctx, baselineSQL); err != nil {
				return fmt.Errorf("create baseline schema: %w", err)
			}
			_, err := notify.LoadOrCreateConfigCipher(notifyKeyPath, 0)
			return err
		},
	}, nil)
	return []*goose.Migration{baseline}
}
