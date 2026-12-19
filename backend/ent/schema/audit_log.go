package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AuditLog records who did what and when. Every field is immutable, because
// history that can be edited proves nothing.
type AuditLog struct{ ent.Schema }

// Mixin of the AuditLog.
func (AuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, CreatedMixin{}}
}

// Fields of the AuditLog.
func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		// Empty for platform actions, such as changing a platform setting.
		field.UUID("tenant_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		// Empty when nobody is logged in, such as after a failed login.
		field.UUID("actor_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("action").NotEmpty().MaxLen(100).Immutable(), // e.g. "project.created"
		field.String("entity_type").NotEmpty().MaxLen(50).Immutable(),
		// Not a foreign key, so the history remains after the record is deleted.
		field.UUID("entity_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		// Extra details, such as the old and new status.
		field.JSON("details", map[string]any{}).Optional().Immutable(),
		field.String("ip_address").MaxLen(45).Default("").Immutable(),
	}
}

// Edges of the AuditLog.
func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tenant", Tenant.Type).Field("tenant_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("actor", User.Type).Field("actor_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// Indexes of the AuditLog.
func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "created_at"), // an organization's history
		index.Fields("created_at"),              // activity of the whole platform
		index.Fields("entity_type", "entity_id"),
	}
}
