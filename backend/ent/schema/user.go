package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// User is a person who can log in.
type User struct{ ent.Schema }

// Mixin of the User. TenantMixin is not used because a Super Admin has no tenant.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("full_name").NotEmpty().MaxLen(100),
		// Unique on the whole platform: the shared login page has no tenant
		// field, so the email alone must identify the user.
		field.String("email").NotEmpty().MaxLen(254).Unique(),
		// Sensitive keeps the hash out of logs and JSON output.
		field.String("password_hash").NotEmpty().Sensitive(),
		field.Enum("role").GoType(domain.Role("")),
		field.Enum("status").GoType(domain.AccountStatus("")).Default(string(domain.AccountActive)),
		field.String("job_title").MaxLen(100).Default(""),
		field.String("phone").MaxLen(30).Default(""),
		// Every JWT contains this number. Raising it makes all older tokens of
		// the user invalid, for example after logout or deactivation.
		field.Int("token_version").Default(1),
		field.Time("last_login_at").Optional().Nillable(),
		// Hash of the one-time code an administrator can use instead of a forgotten
		// password. Empty until the administrator creates one.
		field.String("recovery_code_hash").Optional().Nillable().Sensitive(),
		// Two-factor sign-in. The secret is shared with the authenticator app and is
		// stored encrypted. The last step stops a code from being used twice.
		field.String("totp_secret").Optional().Nillable().Sensitive(),
		field.Bool("totp_enabled").Default(false),
		field.Int64("totp_last_step").Default(0),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tenant", Tenant.Type).Field("tenant_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "role"),
		index.Fields("tenant_id", "status"),
	}
}

// Annotations of the User.
func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"users_role_valid":   oneOf("role", domain.Role("").Values()),
		"users_status_valid": oneOf("status", domain.AccountStatus("").Values()),
		// Stops "A@x.com" and "a@x.com" from becoming two accounts.
		"users_email_lowercase": "email = lower(email)",
		// Only a Super Admin has no tenant, and a Super Admin never has one.
		"users_tenant_matches_role": "(role = 'super_admin') = (tenant_id IS NULL)",
	})}
}
