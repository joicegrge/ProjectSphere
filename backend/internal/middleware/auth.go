package middleware

import (
	"context"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
)

const identityKey = "identity"

// Authenticator turns a token into an identity. AuthService implements it.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (domain.Identity, error)
}

// Authenticate answers "who are you?". It requires the header
// "Authorization: Bearer <token>" and stores the identity for later steps.
func Authenticate(auth Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			stop(c, apperror.Unauthorized("Please sign in to continue."))
			return
		}

		identity, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			stop(c, err)
			return
		}
		c.Set(identityKey, identity)
		c.Next()
	}
}

// RequireRole answers "may you do this?". Only the listed roles pass.
func RequireRole(allowed ...domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(allowed, CurrentIdentity(c).Role) {
			stop(c, apperror.Forbidden("You do not have permission to do this."))
			return
		}
		c.Next()
	}
}

// RequireTenant lets only members of an organization pass. This is what keeps a
// Super Admin away from the business data of organizations.
func RequireTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CurrentIdentity(c).TenantID == nil {
			stop(c, apperror.Forbidden("This area is only for members of an organization."))
			return
		}
		c.Next()
	}
}

// CurrentIdentity returns the logged-in user. It panics if the route is missing
// Authenticate: a programming mistake must fail loudly, never open a door.
func CurrentIdentity(c *gin.Context) domain.Identity {
	return c.MustGet(identityKey).(domain.Identity)
}

// CurrentTenantID returns the tenant of the logged-in user, for routes that are
// protected by RequireTenant. It is the only way handlers learn the tenant.
func CurrentTenantID(c *gin.Context) uuid.UUID {
	return *CurrentIdentity(c).TenantID
}

// stop reports the error and skips all remaining steps of the request.
func stop(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}
