// Command migrate manages the database structure.
//
//	go run ./cmd/migrate up           apply all new migrations
//	go run ./cmd/migrate down         undo the latest migration
//	go run ./cmd/migrate status       list the migrations
//	go run ./cmd/migrate diff NAME    create a migration from changes in ent/schema
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"ariga.io/atlas/sql/sqltool"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"

	"projectsphere/backend/ent/migrate"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
)

// migrationsDir is relative to the backend folder, where the command is run.
const migrationsDir = "migrations"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

// run picks the sub-command.
func run(ctx context.Context, args []string) error {
	// Load also reads the .env file, which diff needs for TEST_DATABASE_URL.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	switch {
	case len(args) == 2 && args[0] == "diff":
		return diff(ctx, args[1])
	case len(args) == 1:
		return apply(ctx, cfg.DatabaseURL, args[0])
	default:
		return errors.New("usage: migrate up | down | status | diff NAME")
	}
}

// apply runs up, down or status on the real database.
func apply(ctx context.Context, databaseURL, command string) error {
	db, err := database.Open(databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	migrator, err := database.NewMigrator(db)
	if err != nil {
		return err
	}

	switch command {
	case "up":
		results, err := migrator.Up(ctx)
		for _, result := range results {
			fmt.Println(result)
		}
		if err == nil && len(results) == 0 {
			fmt.Println("the database is already up to date")
		}
		return err
	case "down":
		result, err := migrator.Down(ctx)
		if err == nil {
			fmt.Println(result)
		}
		return err
	case "status":
		statuses, err := migrator.Status(ctx)
		for _, status := range statuses {
			fmt.Printf("%-8s %s\n", status.State, status.Source.Path)
		}
		return err
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

// diff compares ent/schema with the existing migration files and writes the
// difference to a new file. It replays the files in the empty test database and
// cleans up afterwards, so the real database is not involved.
func diff(ctx context.Context, name string) error {
	testURL := os.Getenv("TEST_DATABASE_URL")
	if testURL == "" {
		return errors.New("TEST_DATABASE_URL is required for diff, see .env.example")
	}

	db, err := database.Open(testURL)
	if err != nil {
		return err
	}
	defer db.Close()

	dir, err := sqltool.NewGooseDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("open migrations folder: %w", err)
	}

	generator, err := schema.NewMigrate(
		entsql.OpenDB(dialect.Postgres, db),
		schema.WithDir(dir),
		schema.WithFormatter(sqltool.GooseFormatter),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithDialect(dialect.Postgres),
		// Include removed columns and indexes. Always review the SQL file
		// before applying it, because dropping a column deletes its data.
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
	)
	if err != nil {
		return err
	}
	return generator.NamedDiff(ctx, name, migrate.Tables...)
}
