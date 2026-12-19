package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"projectsphere/backend/internal/domain"
)

// tenantCode allows lowercase words joined by hyphens, such as "acme-labs".
var tenantCode = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Tenant is one organization that uses the platform.
type Tenant struct{ ent.Schema }

// Mixin of the Tenant.
func (Tenant) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the Tenant.
func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150),
		// Unique identifier that people can read. It never changes.
		field.String("code").Match(tenantCode).MaxLen(50).Unique().Immutable(),
		field.String("contact_name").NotEmpty().MaxLen(100),
		field.String("contact_email").NotEmpty().MaxLen(254),
		field.String("contact_phone").MaxLen(30).Default(""),
		field.String("address").MaxLen(300).Default(""),
		field.String("website").MaxLen(200).Default(""),
		// Organizations are deactivated, never deleted, so no history is lost.
		field.Enum("status").GoType(domain.AccountStatus("")).Default(string(domain.AccountActive)),
	}
}

// Indexes of the Tenant.
func (Tenant) Indexes() []ent.Index {
	return []ent.Index{index.Fields("status")}
}

// Annotations of the Tenant.
func (Tenant) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"tenants_status_valid": oneOf("status", domain.AccountStatus("").Values()),
	})}
}
