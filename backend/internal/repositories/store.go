// Package repositories contains every database query. Queries on tenant data take
// the tenant ID as a parameter and filter by it.
package repositories

import (
	"context"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/database"
)

// Store groups all repositories, so services need only one dependency.
type Store struct {
	client *ent.Client

	Users         *UserRepository
	Tenants       *TenantRepository
	Permissions   *PermissionRepository
	Audit         *AuditRepository
	Settings      *SettingRepository
	Support       *SupportRepository
	Projects      *ProjectRepository
	Tasks         *TaskRepository
	Comments      *CommentRepository
	Attachments   *AttachmentRepository
	Notifications *NotificationRepository
}

// NewStore creates all repositories on one database client.
func NewStore(client *ent.Client) *Store {
	return &Store{
		client:        client,
		Users:         &UserRepository{client: client},
		Tenants:       &TenantRepository{client: client},
		Permissions:   &PermissionRepository{client: client},
		Audit:         &AuditRepository{client: client},
		Settings:      &SettingRepository{client: client},
		Support:       &SupportRepository{client: client},
		Projects:      &ProjectRepository{client: client},
		Tasks:         &TaskRepository{client: client},
		Comments:      &CommentRepository{client: client},
		Attachments:   &AttachmentRepository{client: client},
		Notifications: &NotificationRepository{client: client},
	}
}

// InTx runs fn with a Store that works inside one transaction: all of its changes
// are saved together, or none of them.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) error {
	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		return fn(NewStore(tx.Client()))
	})
}
