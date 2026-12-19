package services

import (
	"context"
	"fmt"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// Authorizer answers "may this user do this?" for the permissions that an
// Organization Admin can switch on and off for the other roles.
//
// It reads the permissions from the database on every call. A permission that an
// administrator removes therefore stops working at once, even for people who are
// already signed in.
type Authorizer struct{ store *repositories.Store }

// NewAuthorizer creates the authorizer.
func NewAuthorizer(store *repositories.Store) *Authorizer {
	return &Authorizer{store: store}
}

// Has reports whether the user has the permission. The Organization Admin always
// does, so that administrators cannot lock themselves out. A user without an
// organization, such as the Super Admin, never does.
func (a *Authorizer) Has(ctx context.Context, identity domain.Identity, permission domain.Permission) (bool, error) {
	if identity.TenantID == nil {
		return false, nil
	}
	if identity.Role == domain.RoleOrgAdmin {
		return true, nil
	}
	has, err := a.store.Permissions.Has(ctx, *identity.TenantID, identity.Role, permission)
	if err != nil {
		return false, fmt.Errorf("check permission: %w", err)
	}
	return has, nil
}

// Require is Has, but it returns the error for the client when the answer is no.
func (a *Authorizer) Require(ctx context.Context, identity domain.Identity, permission domain.Permission) error {
	has, err := a.Has(ctx, identity, permission)
	if err != nil {
		return err
	}
	if !has {
		return apperror.Forbidden("You do not have permission to do this.")
	}
	return nil
}
