// Package handlers contains the HTTP layer: read the request, call a service,
// write the response. Handlers hold no business rules and no database queries.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/dto"
)

// readinessTimeout stops a hanging database from hanging the health check.
const readinessTimeout = 2 * time.Second

// Pinger is anything that can check its connection. *sql.DB already matches it,
// and tests can pass a fake, so they need no real database.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// HealthHandler serves the health-check endpoints.
type HealthHandler struct {
	log *slog.Logger
	db  Pinger
}

// NewHealthHandler creates the handler with its dependencies.
func NewHealthHandler(log *slog.Logger, db Pinger) *HealthHandler {
	return &HealthHandler{log: log, db: db}
}

// Live answers "is the server process running?".
//
//	@Summary	Is the server running?
//	@Tags		Health
//	@Produce	json
//	@Success	200	{object}	dto.HealthResponse
//	@Router		/health [get]
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

// Ready answers "can the server do real work?", so it also checks PostgreSQL.
//
//	@Summary	Can the server reach the database?
//	@Tags		Health
//	@Produce	json
//	@Success	200	{object}	dto.HealthResponse
//	@Failure	503	{object}	dto.ErrorResponse
//	@Router		/health/ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), readinessTimeout)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		h.log.Warn("readiness check failed", "error", err)
		_ = c.Error(apperror.Unavailable("The database is not reachable."))
		return
	}
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok", Database: "connected"})
}
