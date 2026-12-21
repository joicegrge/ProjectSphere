// Command e2e runs the API for the end-to-end test, on a throwaway copy of the database.
//
// It works inside its own schema "e2e" of the TEST database. The schema is emptied at
// every start, migrated and filled with the sample users, so the test always begins
// with the same data and your own data is never touched.
//
// Playwright starts it (frontend/playwright.config.ts). It needs TEST_DATABASE_URL and
// SEED_PASSWORD.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"time"

	"github.com/joho/godotenv"

	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/logger"
	"projectsphere/backend/internal/server"
)

const (
	schema = "e2e"
	port   = "8090" // not 8080, so your own API can keep running
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	// In CI there is no .env, only real variables. Existing variables always win.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read .env file: %w", err)
	}
	testURL := os.Getenv("TEST_DATABASE_URL")
	if testURL == "" || os.Getenv("SEED_PASSWORD") == "" {
		return errors.New("TEST_DATABASE_URL and SEED_PASSWORD are required")
	}

	if err := recreateSchema(ctx, testURL); err != nil {
		return err
	}
	parsed, err := url.Parse(testURL)
	if err != nil {
		return errors.New("TEST_DATABASE_URL is not valid")
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()

	uploads, err := os.MkdirTemp("", "projectsphere-e2e-")
	if err != nil {
		return err
	}
	// From here on, everything (also the seed command) sees only the throwaway copy.
	for key, value := range map[string]string{
		"DATABASE_URL": parsed.String(), "APP_ENV": config.EnvDevelopment, "PORT": port,
		"UPLOAD_DIR": uploads, "JWT_SECRET": rand.Text() + rand.Text(),
	} {
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	migrator, err := database.NewMigrator(db)
	if err != nil {
		return err
	}
	if _, err := migrator.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	seed := exec.CommandContext(ctx, "go", "run", "./cmd/seed")
	seed.Stdout, seed.Stderr = os.Stdout, os.Stderr
	if err := seed.Run(); err != nil {
		return fmt.Errorf("load sample users: %w", err)
	}

	router, err := server.NewRouter(cfg, logger.New(cfg.AppEnv, slog.LevelWarn), db, database.NewEntClient(db))
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe() // runs until Playwright stops the process
}

// recreateSchema empties the area that the test works in. The name is a constant, so
// it is safe to place in the SQL text.
func recreateSchema(ctx context.Context, testURL string) error {
	admin, err := database.Open(testURL)
	if err != nil {
		return err
	}
	defer admin.Close()
	for _, statement := range []string{"DROP SCHEMA IF EXISTS " + schema + " CASCADE", "CREATE SCHEMA " + schema} {
		if _, err := admin.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("prepare the test schema: %w", err)
		}
	}
	return nil
}
