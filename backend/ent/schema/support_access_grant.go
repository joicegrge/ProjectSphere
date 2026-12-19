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

// SupportAccessGrant is a Super Admin's request to view one organization's data.
// It works only after that organization's admin approves it, and only until it
// expires.
type SupportAccessGrant struct{ ent.Schema }

// Mixin of the SupportAccessGrant.
func (SupportAccessGrant) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the SupportAccessGrant.
func (SupportAccessGrant) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("requested_by_id", uuid.UUID{}).Immutable(),
		field.String("reason").NotEmpty().MaxLen(500).Immutable(),
		field.Enum("status").GoType(domain.SupportAccessStatus("")).Default(string(domain.SupportPending)),
		field.UUID("decided_by_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("decided_at").Optional().Nillable(),
		field.Time("expires_at").Optional().Nillable(),
	}
}

// Edges of the SupportAccessGrant.
func (SupportAccessGrant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("requested_by", User.Type).Field("requested_by_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("decided_by", User.Type).Field("decided_by_id").Unique().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// Indexes of the SupportAccessGrant.
func (SupportAccessGrant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("requested_by_id", "status"),
	}
}

// Annotations of the SupportAccessGrant.
func (SupportAccessGrant) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"support_access_status_valid": oneOf("status", domain.SupportAccessStatus("").Values()),
		// Access can never be approved without an approver and an end time.
		"support_access_approval_complete": "status <> 'approved' OR (decided_by_id IS NOT NULL AND expires_at IS NOT NULL)",
	})}
}
