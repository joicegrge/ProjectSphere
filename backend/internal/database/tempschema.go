package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

// OpenTempSchema opens a connection to a new, empty PostgreSQL schema (a private
// area inside the database). The returned function deletes it again.
//
// Tests and the migration generator use it, so they always start clean and never
// touch each other's data. Only ever call it with the test database.
func OpenTempSchema(ctx context.Context, databaseURL string) (*sql.DB, func() error, error) {
	admin, err := Open(databaseURL)
	if err != nil {
		return nil, nil, err
	}

	// The name is generated here, so it is safe to place in the SQL text.
	name := "tmp_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+name); err != nil {
		return nil, nil, errors.Join(fmt.Errorf("create temporary schema: %w", err), admin.Close())
	}
	dropSchema := func() error {
		// A separate context, so clean-up still works after ctx was cancelled.
		_, err := admin.ExecContext(context.Background(), "DROP SCHEMA "+name+" CASCADE")
		return errors.Join(err, admin.Close())
	}

	// search_path makes every table name refer to the new schema.
	db, err := openWithSearchPath(databaseURL, name)
	if err != nil {
		return nil, nil, errors.Join(err, dropSchema())
	}
	cleanup := func() error { return errors.Join(db.Close(), dropSchema()) }
	return db, cleanup, nil
}

// openWithSearchPath adds the search_path setting to the connection string.
func openWithSearchPath(databaseURL, schemaName string) (*sql.DB, error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return nil, errors.New("the database URL is not valid")
	}
	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return Open(parsed.String())
}
