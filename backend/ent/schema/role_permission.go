package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"projectsphere/backend/internal/domain"
)

// RolePermission allows one action for one role inside one organization.
// If the row does not exist, the action is forbidden.
type RolePermission struct{ ent.Schema }

// Mixin of the RolePermission.
func (RolePermission) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}}
}

// Fields of the RolePermission.
func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("role").GoType(domain.Role("")).Immutable(),
		field.Enum("permission").GoType(domain.Permission("")).Immutable(),
	}
}

// Indexes of the RolePermission.
func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "role", "permission").Unique()}
}

// Annotations of the RolePermission.
func (RolePermission) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		// Organization Admins always have every permission, so only these two
		// roles can be configured.
		"role_permissions_role_configurable": "role IN ('project_manager', 'team_member')",
		"role_permissions_permission_valid":  oneOf("permission", domain.Permission("").Values()),
	})}
}
