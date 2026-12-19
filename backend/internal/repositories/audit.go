package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/predicate"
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

// PlatformActivity returns entries whose action starts with one of the prefixes,
// newest first. The caller names the prefixes, so that business activity of
// organizations, such as "project.created", is never included.
func (r *AuditRepository) PlatformActivity(ctx context.Context, prefixes []string, paging Paging) ([]*ent.AuditLog, int, error) {
	matches := make([]predicate.AuditLog, len(prefixes))
	for i, prefix := range prefixes {
		matches[i] = auditlog.ActionHasPrefix(prefix)
	}
	query := r.client.AuditLog.Query().Where(auditlog.Or(matches...))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	entries, err := query.WithTenant().WithActor().
		Order(ent.Desc(auditlog.FieldCreatedAt), ent.Desc(auditlog.FieldID)).
		Offset(paging.offset()).Limit(paging.PageSize).
		All(ctx)
	return entries, total, err
}
