package services

import (
	"context"
	"fmt"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/repositories"
)

// platformCategories are the kinds of activity that concern the platform. Business
// activity, such as projects and tasks, belongs to the organizations and is missing
// on purpose.
var platformCategories = map[string]string{
	"organizations": "tenant.",
	"sign_ins":      "auth.",
	"support":       "support.",
	"settings":      "settings.",
}

// ActivityService reads the history of the platform.
type ActivityService struct{ store *repositories.Store }

// NewActivityService creates the service.
func NewActivityService(store *repositories.Store) *ActivityService {
	return &ActivityService{store: store}
}

// Platform returns one page of platform activity. An empty category means all.
func (s *ActivityService) Platform(ctx context.Context, category string, paging repositories.Paging) (Page[*ent.AuditLog], error) {
	var prefixes []string
	for name, prefix := range platformCategories {
		if category == "" || category == name {
			prefixes = append(prefixes, prefix)
		}
	}
	entries, total, err := s.store.Audit.PlatformActivity(ctx, prefixes, paging)
	if err != nil {
		return Page[*ent.AuditLog]{}, fmt.Errorf("list platform activity: %w", err)
	}
	return Page[*ent.AuditLog]{Items: entries, Total: total}, nil
}
