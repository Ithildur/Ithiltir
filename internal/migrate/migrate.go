package migrate

import (
	"database/sql"

	"dash/db/migrations"

	kitmigration "github.com/Ithildur/EiluneKit/postgres/migration"
)

// New returns this application's Kit migration configuration.
func New(db *sql.DB, notifyKeyPath string) kitmigration.Config {
	return kitmigration.Config{
		DB:           db,
		Migrations:   migrations.Files(),
		LockID:       migrations.LockID,
		GoMigrations: migrations.Go(notifyKeyPath),
	}
}
