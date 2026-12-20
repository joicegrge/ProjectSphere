package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// auditCategories are the kinds of history an organization can filter by. The value is
// the start of the action names. The names are fixed here, so a request can never
// choose its own text to search for.
var auditCategories = map[string]string{
	"sign_ins": "auth.", "users": "user.", "projects": "project.", "tasks": "task.",
	"comments": "comment.", "files": "attachment.", "settings": "organization.", "permissions": "permissions.",
}

// AuditCategoryNames lists the allowed categories, for the request check.
func AuditCategoryNames() []string {
	names := make([]string, 0, len(auditCategories))
	for name := range auditCategories {
		names = append(names, name)
	}
	return names
}

// AuditService lets an organization read its own history.
type AuditService struct {
	store *repositories.Store
	authz *Authorizer
}

// NewAuditService creates the service.
func NewAuditService(store *repositories.Store, authz *Authorizer) *AuditService {
	return &AuditService{store: store, authz: authz}
}

// List returns one page of the history of the organization. It needs the permission
// audit.view, which is checked on every request.
func (s *AuditService) List(ctx context.Context, identity domain.Identity, tenantID uuid.UUID, category string, actorID *uuid.UUID, paging repositories.Paging) (Page[*ent.AuditLog], error) {
	if err := s.authz.Require(ctx, identity, domain.PermAuditView); err != nil {
		return Page[*ent.AuditLog]{}, err
	}
	entries, total, err := s.store.Audit.ForOrganization(ctx, tenantID,
		repositories.AuditFilter{Prefix: auditCategories[category], ActorID: actorID}, paging)
	if err != nil {
		return Page[*ent.AuditLog]{}, fmt.Errorf("list audit log: %w", err)
	}
	return Page[*ent.AuditLog]{Items: entries, Total: total}, nil
}
