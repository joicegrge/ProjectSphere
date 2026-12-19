package middleware

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/dto"
)

// ErrorHandler is the one place where errors become HTTP responses.
// Handlers only call c.Error(err) and return.
func ErrorHandler(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Nothing to do without an error, or if a response was already sent.
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err

		// Expected errors are shown as they are. Unexpected ones are logged in
		// full, while the client only receives a generic message.
		var appErr *apperror.Error
		if !errors.As(err, &appErr) {
			log.Error("unexpected error", "request_id", c.GetString(requestIDKey), "error", err)
			appErr = apperror.Internal()
		}
		writeError(c, appErr)
	}
}

// Recovery catches a panic in a handler, so that one broken request returns a
// 500 response instead of crashing the whole server.
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		log.Error("panic recovered", "request_id", c.GetString(requestIDKey), "panic", recovered)
		writeError(c, apperror.Internal())
	})
}

// writeError sends the standard error JSON and stops the request.
func writeError(c *gin.Context, appErr *apperror.Error) {
	c.AbortWithStatusJSON(appErr.Status, dto.ErrorResponse{Error: dto.ErrorBody{
		Code:      appErr.Code,
		Message:   appErr.Message,
		RequestID: c.GetString(requestIDKey),
		Fields:    appErr.Fields,
	}})
}
