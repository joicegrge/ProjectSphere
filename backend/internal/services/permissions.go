package services

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// configurableRoles are the roles whose permissions an Organization Admin can change.
// The Organization Admin always has every permission, so that admins cannot lock
// themselves out.
var configurableRoles = []domain.Role{domain.RoleProjectManager, domain.RoleTeamMember}

// PermissionService lets an Organization Admin decide what the other roles may do.
type PermissionService struct{ store *repositories.Store }

// NewPermissionService creates the service.
func NewPermissionService(store *repositories.Store) *PermissionService {
	return &PermissionService{store: store}
}

// Get returns the permissions of every configurable role in the organization.
func (s *PermissionService) Get(ctx context.Context, tenantID uuid.UUID) (map[domain.Role][]domain.Permission, error) {
	matrix := make(map[domain.Role][]domain.Permission, len(configurableRoles))
	for _, role := range configurableRoles {
		permissions, err := s.store.Permissions.ForRole(ctx, tenantID, role)
		if err != nil {
			return nil, fmt.Errorf("load permissions: %w", err)
		}
		matrix[role] = permissions
	}
	return matrix, nil
}

// Set gives the role exactly the listed permissions, and records what changed.
func (s *PermissionService) Set(ctx context.Context, actor Actor, tenantID uuid.UUID, role domain.Role, wanted []domain.Permission) ([]domain.Permission, error) {
	if !slices.Contains(configurableRoles, role) {
		return nil, apperror.NotFound("This role cannot be configured.")
	}
	wanted = unique(wanted)

	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		before, err := tx.Permissions.ForRole(ctx, tenantID, role)
		if err != nil {
			return err
		}
		if err := tx.Permissions.Replace(ctx, tenantID, role, wanted); err != nil {
			return err
		}

		added, removed := difference(before, wanted)
		if len(added) == 0 && len(removed) == 0 {
			return nil
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			TenantID: &tenantID, ActorID: &actor.UserID, Action: "permissions.updated",
			EntityType: "role", IPAddress: actor.IPAddress,
			Details: map[string]any{"role": string(role), "added": added, "removed": removed},
		})
	})
	if err != nil {
		return nil, fmt.Errorf("update permissions: %w", err)
	}
	return s.store.Permissions.ForRole(ctx, tenantID, role)
}

// unique removes duplicates and puts the permissions in a fixed order.
func unique(permissions []domain.Permission) []domain.Permission {
	out := slices.Clone(permissions)
	slices.Sort(out)
	return slices.Compact(out)
}

// difference returns what is new in "after", and what is missing from it.
func difference(before, after []domain.Permission) (added, removed []string) {
	for _, permission := range after {
		if !slices.Contains(before, permission) {
			added = append(added, string(permission))
		}
	}
	for _, permission := range before {
		if !slices.Contains(after, permission) {
			removed = append(removed, string(permission))
		}
	}
	return added, removed
}
