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

// Project is a piece of work that an organization plans and delivers.
type Project struct{ ent.Schema }

// Mixin of the Project.
func (Project) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the Project.
func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150),
		field.String("description").MaxLen(5000).SchemaType(textColumn()).Default(""),
		field.Enum("status").GoType(domain.ProjectStatus("")).Default(string(domain.ProjectPlanning)),
		field.Enum("priority").GoType(domain.Priority("")).Default(string(domain.PriorityMedium)),
		field.Time("start_date").SchemaType(dateOnly()),
		field.Time("end_date").SchemaType(dateOnly()).Optional().Nillable(),
		field.UUID("manager_id", uuid.UUID{}),
	}
}

// Edges of the Project.
func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		// Every project has a manager, so ownership is always clear.
		edge.To("manager", User.Type).Field("manager_id").Unique().Required().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		// Cascade: deleting a project also deletes its members and tasks.
		edge.To("members", ProjectMember.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("tasks", Task.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Project. The list indexes start with tenant_id because those
// queries always filter by tenant.
func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "created_at"),
		index.Fields("manager_id"),
	}
}

// Annotations of the Project.
func (Project) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"projects_status_valid":   oneOf("status", domain.ProjectStatus("").Values()),
		"projects_priority_valid": oneOf("priority", domain.Priority("").Values()),
		"projects_dates_in_order": "end_date IS NULL OR end_date >= start_date",
	})}
}
