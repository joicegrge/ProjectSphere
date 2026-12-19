package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/rolepermission"
	"projectsphere/backend/internal/domain"
)

// PermissionRepository reads and changes what each role may do in an organization.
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

// Has reports whether the role has the permission in this organization.
func (r *PermissionRepository) Has(ctx context.Context, tenantID uuid.UUID, role domain.Role, permission domain.Permission) (bool, error) {
	return r.client.RolePermission.Query().
		Where(rolepermission.TenantID(tenantID), rolepermission.RoleEQ(role), rolepermission.PermissionEQ(permission)).
		Exist(ctx)
}

// Replace gives the role exactly the listed permissions in this organization. It
// must run inside a transaction, because it deletes first and creates afterwards.
func (r *PermissionRepository) Replace(ctx context.Context, tenantID uuid.UUID, role domain.Role, permissions []domain.Permission) error {
	_, err := r.client.RolePermission.Delete().
		Where(rolepermission.TenantID(tenantID), rolepermission.RoleEQ(role)).
		Exec(ctx)
	if err != nil || len(permissions) == 0 {
		return err
	}

	rows := make([]*ent.RolePermissionCreate, len(permissions))
	for i, permission := range permissions {
		rows[i] = r.client.RolePermission.Create().
			SetTenantID(tenantID).SetRole(role).SetPermission(permission)
	}
	return r.client.RolePermission.CreateBulk(rows...).Exec(ctx)
}
