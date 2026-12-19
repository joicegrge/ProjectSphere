package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
)

// AuditRepository stores the activity history. It has no update or delete.
type AuditRepository struct{ client *ent.Client }

// AuditEntry describes one action.
type AuditEntry struct {
	TenantID   *uuid.UUID // nil for platform actions
	ActorID    *uuid.UUID // nil when nobody is logged in
	Action     string     // e.g. "auth.login"
	EntityType string     // e.g. "user"
	EntityID   *uuid.UUID
	Details    map[string]any // must never contain secrets
	IPAddress  string
}

// Record saves one entry.
func (r *AuditRepository) Record(ctx context.Context, entry AuditEntry) error {
	create := r.client.AuditLog.Create().
		SetNillableTenantID(entry.TenantID).
		SetNillableActorID(entry.ActorID).
		SetAction(entry.Action).
		SetEntityType(entry.EntityType).
		SetNillableEntityID(entry.EntityID).
		SetIPAddress(entry.IPAddress)
	if entry.Details != nil {
		create.SetDetails(entry.Details)
	}
	return create.Exec(ctx)
}
