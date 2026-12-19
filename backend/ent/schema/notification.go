package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Notification is an in-app alert for one user.
type Notification struct{ ent.Schema }

// Mixin of the Notification.
func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}}
}

// Fields of the Notification.
func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("type").NotEmpty().MaxLen(50).Immutable(), // e.g. "task.assigned"
		field.String("title").NotEmpty().MaxLen(200).Immutable(),
		field.String("message").MaxLen(500).Default("").Immutable(),
		// What the alert is about. This is not a foreign key, so the alert
		// remains when the project or task is deleted.
		field.String("entity_type").MaxLen(50).Default("").Immutable(),
		field.UUID("entity_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.Time("read_at").Optional().Nillable(), // empty means unread
	}
}

// Edges of the Notification.
func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).Field("user_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// Indexes of the Notification.
func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "read_at"), // unread counter
		index.Fields("user_id", "created_at"),
	}
}
