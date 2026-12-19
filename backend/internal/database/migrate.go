package database

import (
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"

	"projectsphere/backend/migrations"
)

// NewMigrator returns the tool that applies our SQL files in order. It records
// the finished ones in the table goose_db_version, so each file runs only once.
func NewMigrator(db *sql.DB) (*goose.Provider, error) {
	migrator, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	return migrator, nil
}
