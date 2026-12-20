package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/dto"
)

const testSecret = "only-for-tests-0123456789-abcdefgh"

// fakeDB stands in for PostgreSQL and returns whatever error the test needs.
type fakeDB struct{ err error }

func (f fakeDB) PingContext(context.Context) error { return f.err }

// newTestRouter builds the real router with a fake database and silent logs.
func newTestRouter(t *testing.T, dbErr error) *gin.Engine {
	t.Helper()
	cfg := config.Config{AppEnv: config.EnvTest, JWTSecret: testSecret, UploadDir: t.TempDir()}
	// These tests never reach the database, so they need no Ent client.
	router, err := NewRouter(cfg, slog.New(slog.DiscardHandler), fakeDB{err: dbErr}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return router
}

// get sends a GET request straight to the router, without a network.
func get(router http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// TestRoutes checks status codes and the shared error format.
func TestRoutes(t *testing.T) {
	dbDown := errors.New("secret connection details")

	tests := []struct {
		name       string
		path       string
		dbErr      error
		wantStatus int
		wantCode   string // expected error code, empty for success
	}{
		{"live", "/api/v1/health", nil, http.StatusOK, ""},
		{"live even when database is down", "/api/v1/health", dbDown, http.StatusOK, ""},
		{"ready", "/api/v1/health/ready", nil, http.StatusOK, ""},
		{"not ready when database is down", "/api/v1/health/ready", dbDown, http.StatusServiceUnavailable, "service_unavailable"},
		{"unknown endpoint", "/api/v1/nope", nil, http.StatusNotFound, "not_found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(newTestRouter(t, tt.dbErr), tt.path)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantCode == "" {
				return
			}

			var body dto.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not JSON: %v", err)
			}
			if body.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", body.Error.Code, tt.wantCode)
			}
			if body.Error.RequestID == "" || body.Error.RequestID != rec.Header().Get("X-Request-ID") {
				t.Error("request ID in the body and the header must match")
			}
			if strings.Contains(rec.Body.String(), dbDown.Error()) {
				t.Error("internal error details leaked to the client")
			}
		})
	}
}

// TestUnexpectedFailuresAreHidden checks that plain errors and panics both
// become a generic 500 response.
func TestUnexpectedFailuresAreHidden(t *testing.T) {
	router := newTestRouter(t, nil)
	router.GET("/error", func(c *gin.Context) { _ = c.Error(errors.New("secret")) })
	router.GET("/panic", func(*gin.Context) { panic("secret") })

	for _, path := range []string{"/error", "/panic"} {
		rec := get(router, path)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d, want 500", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret") || !strings.Contains(rec.Body.String(), "internal_error") {
			t.Errorf("%s: unexpected body %s", path, rec.Body)
		}
	}
}
