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

// Task is one unit of work inside a project.
type Task struct{ ent.Schema }

// Mixin of the Task.
func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the Task.
func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("project_id", uuid.UUID{}).Immutable(),
		field.String("title").NotEmpty().MaxLen(200),
		field.String("description").MaxLen(5000).SchemaType(textColumn()).Default(""),
		field.Enum("status").GoType(domain.TaskStatus("")).Default(string(domain.TaskTodo)),
		field.Enum("priority").GoType(domain.Priority("")).Default(string(domain.PriorityMedium)),
		field.Time("due_date").SchemaType(dateOnly()).Optional().Nillable(),
		// Empty until somebody is assigned.
		field.UUID("assignee_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("created_by_id", uuid.UUID{}).Immutable(),
		// Set when the task is done, for the "completed work" statistics.
		field.Time("completed_at").Optional().Nillable(),
	}
}

// Edges of the Task.
func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").
			Unique().Required().Immutable(),
		edge.To("assignee", User.Type).Field("assignee_id").Unique().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("created_by", User.Type).Field("created_by_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
		// Cascade: deleting a task also deletes its comments and file records.
		edge.To("comments", Comment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("attachments", Attachment.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Task, one for each common way of listing tasks.
func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "due_date"), // overdue tasks
		index.Fields("project_id", "status"),  // project page and progress
		index.Fields("assignee_id", "status"), // My Tasks
	}
}

// Annotations of the Task.
func (Task) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"tasks_status_valid":   oneOf("status", domain.TaskStatus("").Values()),
		"tasks_priority_valid": oneOf("priority", domain.Priority("").Values()),
		// completed_at and the status can never contradict each other.
		"tasks_completed_at_matches_status": "(status = 'done') = (completed_at IS NOT NULL)",
	})}
}
