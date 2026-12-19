// Package schema defines the database tables. Ent generates type-safe Go code
// and the SQL migrations from these definitions.
package schema

import (
	"fmt"
	"strings"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
)

// A mixin is a reusable set of columns that several tables share.

// IDMixin adds a UUID primary key. UUIDs cannot be guessed like 1, 2, 3, and
// version 7 starts with the time, which keeps the index fast.
type IDMixin struct{ mixin.Schema }

// Fields of the IDMixin.
func (IDMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(newID).Immutable(),
	}
}

// CreatedMixin adds the creation time.
type CreatedMixin struct{ mixin.Schema }

// Fields of the CreatedMixin.
func (CreatedMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

// UpdatedMixin adds the time of the last change, which Ent keeps up to date.
type UpdatedMixin struct{ mixin.Schema }

// Fields of the UpdatedMixin.
func (UpdatedMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// TenantMixin marks a table as owned by one organization. tenant_id is required
// and can never be changed, so a record cannot move to another organization.
type TenantMixin struct{ mixin.Schema }

// Fields of the TenantMixin.
func (TenantMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the TenantMixin: the foreign key to the tenants table.
func (TenantMixin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tenant", Tenant.Type).Field("tenant_id").
			Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

// newID creates a version 7 UUID.
func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// dateOnly stores a calendar date without a time of day.
func dateOnly() map[string]string {
	return map[string]string{dialect.Postgres: "date"}
}

// textColumn uses PostgreSQL's text type for long values.
func textColumn() map[string]string {
	return map[string]string{dialect.Postgres: "text"}
}

// oneOf builds a CHECK rule, so PostgreSQL itself rejects values that are not in
// the list, even when they do not come through this application.
func oneOf(column string, values []string) string {
	return fmt.Sprintf("%s IN ('%s')", column, strings.Join(values, "', '"))
}

// checks attaches named CHECK rules to a table.
func checks(rules map[string]string) entsql.Annotation {
	return entsql.Annotation{Checks: rules}
}
