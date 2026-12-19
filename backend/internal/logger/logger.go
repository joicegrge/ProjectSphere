// Package logger creates the application's structured logger.
//
// Structured means every log line is a set of key=value pairs, so logs can be
// searched by fields such as request_id or status.
package logger

import (
	"log/slog"
	"os"

	"projectsphere/backend/internal/config"
)

// New returns a JSON logger for production (easy for tools to read) and a
// plain text logger everywhere else (easy for people to read).
func New(appEnv string, level slog.Level) *slog.Logger {
	options := &slog.HandlerOptions{Level: level}

	if appEnv == config.EnvProduction {
		return slog.New(slog.NewJSONHandler(os.Stdout, options))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, options))
}
