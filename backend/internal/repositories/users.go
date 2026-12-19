package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/domain"
)

// UserRepository reads and writes users.
type UserRepository struct{ client *ent.Client }

// FindByEmail finds a user on the whole platform, with their tenant. It is meant
// only for login, where the tenant is not known yet.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().Where(user.Email(email)).WithTenant().Only(ctx)
}

// FindSelf loads the logged-in user, with their tenant. The ID must come from a
// verified token and never from the request.
func (r *UserRepository) FindSelf(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().Where(user.ID(id)).WithTenant().Only(ctx)
}

// NewUser is the data of a user that is being created.
type NewUser struct {
	TenantID     uuid.UUID
	FullName     string
	Email        string // must be lowercase
	PasswordHash string
	Role         domain.Role
}

// EmailExists reports whether anybody on the platform already uses the email.
func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	return r.client.User.Query().Where(user.Email(email)).Exist(ctx)
}

// Create saves a new, active member of an organization.
func (r *UserRepository) Create(ctx context.Context, data NewUser) (*ent.User, error) {
	return r.client.User.Create().
		SetTenantID(data.TenantID).
		SetFullName(data.FullName).
		SetEmail(data.Email).
		SetPasswordHash(data.PasswordHash).
		SetRole(data.Role).
		Save(ctx)
}

// Count returns the number of users of an organization.
func (r *UserRepository) Count(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.User.Query().Where(user.TenantID(tenantID)).Count(ctx)
}

// RecordLogin stores the time of a successful login.
func (r *UserRepository) RecordLogin(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).SetLastLoginAt(time.Now()).Exec(ctx)
}

// RevokeTokens makes every token that the user already has invalid.
func (r *UserRepository) RevokeTokens(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).AddTokenVersion(1).Exec(ctx)
}
