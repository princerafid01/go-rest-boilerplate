package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	migrate "github.com/rubenv/sql-migrate"
)

func MigrateDB(db *sqlx.DB, dir string) error {
	source := &migrate.FileMigrationSource{Dir: dir}
	n, err := migrate.Exec(db.DB, "postgres", source, migrate.Up)
	if err != nil {
		return fmt.Errorf("migration error: %w", err)
	}
	fmt.Printf("Applied %d migration(s)\n", n)
	return nil
}
