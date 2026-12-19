package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Attachment describes a file uploaded to a task. The file itself is stored on
// disk, because large files would make the database slow.
type Attachment struct{ ent.Schema }

// Mixin of the Attachment.
func (Attachment) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, TenantMixin{}, CreatedMixin{}}
}

// Fields of the Attachment.
func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}).Immutable(),
		field.UUID("uploaded_by_id", uuid.UUID{}).Immutable(),
		// The name the user sees. It is never used as a path on disk.
		field.String("file_name").NotEmpty().MaxLen(255).Immutable(),
		// Random name on disk, so an uploaded name cannot overwrite other files.
		field.String("storage_key").NotEmpty().MaxLen(255).Unique().Immutable().Sensitive(),
		field.String("content_type").NotEmpty().MaxLen(150).Immutable(),
		field.Int64("size_bytes").Positive().Immutable(),
	}
}

// Edges of the Attachment.
func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").
			Unique().Required().Immutable(),
		edge.To("uploaded_by", User.Type).Field("uploaded_by_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// Indexes of the Attachment.
func (Attachment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("task_id", "created_at")}
}

// Annotations of the Attachment.
func (Attachment) Annotations() []schema.Annotation {
	return []schema.Annotation{checks(map[string]string{
		"attachments_size_positive": "size_bytes > 0",
	})}
}
