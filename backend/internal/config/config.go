// Package config reads all application settings from environment variables.
//
// Keeping settings outside the code means the same program runs on a laptop,
// in Docker and in production, and passwords are never committed to Git.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Environment names accepted in APP_ENV.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// minSecretLength keeps the token signature impossible to guess.
const minSecretLength = 32

// Config holds every setting the application needs.
type Config struct {
	AppEnv      string     // development, test or production
	Port        string     // port the API listens on
	LogLevel    slog.Level // debug, info, warn or error
	DatabaseURL string     // PostgreSQL connection string
	JWTSecret   string     // signs the login tokens
	UploadDir   string     // folder for uploaded files

	// TrustedProxies may report the visitor's real IP address.
	TrustedProxies []string
}

// Load reads the .env file (when there is one), then the environment, and
// validates the result so that a wrong setting fails at start-up.
func Load() (Config, error) {
	// A missing .env is normal in Docker and CI, where real environment
	// variables are used. Any other problem, such as a typo, is reported.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env file: %w", err)
	}

	cfg := Config{
		AppEnv:      getEnv("APP_ENV", EnvDevelopment),
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		UploadDir:   getEnv("UPLOAD_DIR", "uploads"),
	}

	if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
		for proxy := range strings.SplitSeq(proxies, ",") {
			cfg.TrustedProxies = append(cfg.TrustedProxies, strings.TrimSpace(proxy))
		}
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL is invalid: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// validate checks the settings that would otherwise fail later in confusing ways.
func (c Config) validate() error {
	switch c.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		return fmt.Errorf("APP_ENV must be development, test or production, got %q", c.AppEnv)
	}

	if port, err := strconv.Atoi(c.Port); err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("PORT must be a number from 1 to 65535, got %q", c.Port)
	}
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required: copy backend/.env.example to backend/.env and fill it in")
	}
	if len(c.JWTSecret) < minSecretLength {
		return fmt.Errorf("JWT_SECRET must have at least %d characters, see backend/.env.example", minSecretLength)
	}
	return nil
}

// getEnv returns the variable's value, or fallback when it is empty.
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
