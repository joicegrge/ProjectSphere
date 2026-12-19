// Package server builds the Gin router: middleware first, then the routes.
package server

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/handlers"
	"projectsphere/backend/internal/middleware"
)

// NewRouter connects every URL of the API to its handler.
func NewRouter(cfg config.Config, log *slog.Logger, db handlers.Pinger) *gin.Engine {
	// Gin's own debug output is only useful during development.
	if cfg.AppEnv != config.EnvDevelopment {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Order matters: each middleware wraps the ones after it. The ID comes first
	// so that every log line has it, and Recovery sits inside Logger so that a
	// request that panicked is still logged.
	router.Use(
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Recovery(log),
		middleware.ErrorHandler(log),
	)

	// Unknown URLs use the same JSON error shape as everything else.
	router.NoRoute(func(c *gin.Context) {
		_ = c.Error(apperror.NotFound("This endpoint does not exist."))
	})

	// Every route lives under /api/v1, so a future v2 can exist next to it.
	api := router.Group("/api/v1")

	health := handlers.NewHealthHandler(log, db)
	api.GET("/health", health.Live)
	api.GET("/health/ready", health.Ready)

	return router
}
