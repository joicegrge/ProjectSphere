package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// PlatformSetting is one platform-wide setting, managed by the Super Admin.
type PlatformSetting struct{ ent.Schema }

// Mixin of the PlatformSetting.
func (PlatformSetting) Mixin() []ent.Mixin {
	return []ent.Mixin{IDMixin{}, CreatedMixin{}, UpdatedMixin{}}
}

// Fields of the PlatformSetting.
func (PlatformSetting) Fields() []ent.Field {
	return []ent.Field{
		field.String("key").NotEmpty().MaxLen(100).Unique().Immutable(),
		field.String("value").MaxLen(1000).Default(""),
		field.String("description").MaxLen(300).Default(""),
		field.UUID("updated_by_id", uuid.UUID{}).Optional().Nillable(),
	}
}

// Edges of the PlatformSetting.
func (PlatformSetting) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("updated_by", User.Type).Field("updated_by_id").Unique().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}
