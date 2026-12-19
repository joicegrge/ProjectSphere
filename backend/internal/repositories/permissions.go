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

// CreateDefaults gives a new organization the standard permissions.
func (r *PermissionRepository) CreateDefaults(ctx context.Context, tenantID uuid.UUID) error {
	var rows []*ent.RolePermissionCreate
	for role, permissions := range domain.DefaultPermissions() {
		for _, permission := range permissions {
			rows = append(rows, r.client.RolePermission.Create().
				SetTenantID(tenantID).SetRole(role).SetPermission(permission))
		}
	}
	return r.client.RolePermission.CreateBulk(rows...).Exec(ctx)
}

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
