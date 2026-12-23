package services

// The one thing a Super Admin may do with an organization's users: give an
// administrator who forgot the password a new temporary one. Other roles are reset by
// their own administrator, and the history of the organization shows who did it.

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
)

// Admins lists the active administrators of an organization.
func (s *UserService) Admins(ctx context.Context, tenantID uuid.UUID) ([]*ent.User, error) {
	admins, err := s.store.Users.ActiveAdmins(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list administrators: %w", err)
	}
	return admins, nil
}

// ResetAdminPassword sets a new password for an administrator and ends their
// sessions. Anybody else, also a user of another organization, gives "not found".
func (s *UserService) ResetAdminPassword(ctx context.Context, actor Actor, tenantID, id uuid.UUID, password string) error {
	admins, err := s.Admins(ctx, tenantID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(admins, func(admin *ent.User) bool { return admin.ID == id }) {
		return apperror.NotFound("This administrator does not exist.")
	}
	return s.ResetPassword(ctx, actor, tenantID, id, password)
}
