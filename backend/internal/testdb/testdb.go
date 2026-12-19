// Package testdb gives each test its own empty, fully migrated database area on a
// real PostgreSQL server. Only test files import it.
package testdb

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/joho/godotenv"

	"projectsphere/backend/internal/database"
)

// New returns a connection to a new schema that has all our tables. The schema is
// deleted when the test ends.
func New(t *testing.T) *sql.DB {
	t.Helper()

	// Tests run inside their own package folder, so find backend/.env from the
	// location of this file. In CI there is no .env, only real variables.
	_, thisFile, _, _ := runtime.Caller(0)
	_ = godotenv.Load(filepath.Join(filepath.Dir(thisFile), "..", "..", ".env"))

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		// In CI a missing database must fail, or the tests would pass unnoticed.
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is not set")
		}
		t.Skip("TEST_DATABASE_URL is not set, skipping database test")
	}

	ctx := context.Background()
	db, cleanup, err := database.OpenTempSchema(ctx, url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(); err != nil {
			t.Errorf("clean up test database: %v", err)
		}
	})

	migrator, err := database.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return db
}
