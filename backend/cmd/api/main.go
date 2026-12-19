// Command api is the entry point of the ProjectSphere backend.
//
// main only wires the pieces together, in this order:
// configuration -> logger -> database -> router -> HTTP server.
// Business logic never belongs in this file.
//
//	@title						ProjectSphere API
//	@version					1.0
//	@description				Multi-tenant project and task management. Sign in first, then click Authorize and enter: Bearer <token>
//	@BasePath					/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/logger"
	"projectsphere/backend/internal/server"
)

// shutdownTimeout is how long running requests get to finish when we stop.
const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run holds the real start-up logic. It returns errors instead of calling
// os.Exit so that the deferred clean-up (closing the database) always happens.
func run() error {
	// 1. Read settings from environment variables / the .env file.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// 2. Create the structured logger and make it the default for the app.
	log := logger.New(cfg.AppEnv, cfg.LogLevel)
	slog.SetDefault(log)

	// 3. Open the PostgreSQL connection pool.
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// Report the database state at start-up. A failure is only a warning: the
	// server keeps running and the readiness endpoint reports "unavailable".
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 3*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		log.Warn("database is not reachable, check DATABASE_URL in backend/.env", "error", err)
	} else {
		log.Info("database connected")
	}
	cancelPing()

	// 4. Build the HTTP server with all routes and middleware.
	router, err := server.NewRouter(cfg, log, db, database.NewEntClient(db))
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second, // protects against slow-client attacks
	}

	// 5. Listen in the background so this goroutine can wait for Ctrl+C.
	serverErr := make(chan error, 1)
	go func() {
		log.Info("server listening", "port", cfg.Port, "env", cfg.AppEnv)
		serverErr <- srv.ListenAndServe()
	}()

	stop, cancelStop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelStop()

	select {
	case err := <-serverErr: // for example, the port is already in use
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-stop.Done(): // Ctrl+C, or "docker stop"
		log.Info("shutting down")
	}

	// 6. Graceful shutdown: refuse new requests, let running ones finish.
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(ctx)
}
