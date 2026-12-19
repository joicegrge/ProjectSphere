package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/user"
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

// RecordLogin stores the time of a successful login.
func (r *UserRepository) RecordLogin(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).SetLastLoginAt(time.Now()).Exec(ctx)
}

// RevokeTokens makes every token that the user already has invalid.
func (r *UserRepository) RevokeTokens(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).AddTokenVersion(1).Exec(ctx)
}
