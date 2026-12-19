package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/rolepermission"
	"projectsphere/backend/internal/domain"
)

// PermissionRepository reads what each role may do in an organization.
type PermissionRepository struct{ client *ent.Client }

// ForRole lists the permissions of one role in one organization.
func (r *PermissionRepository) ForRole(ctx context.Context, tenantID uuid.UUID, role domain.Role) ([]domain.Permission, error) {
	rows, err := r.client.RolePermission.Query().
		Where(rolepermission.TenantID(tenantID), rolepermission.RoleEQ(role)).
		Order(rolepermission.ByPermission()).
		All(ctx)
	if err != nil {
		return nil, err
	}

	permissions := make([]domain.Permission, len(rows))
	for i, row := range rows {
		permissions[i] = row.Permission
	}
	return permissions, nil
}
