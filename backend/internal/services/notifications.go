package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/repositories"
)

// Alert is the content of an alert before it is sent to people.
type Alert struct {
	Type       string
	Title      string
	Message    string
	EntityType string
	EntityID   uuid.UUID
}

// notify sends an alert to several people inside the transaction of the action that
// caused it, so an alert exists only when the action really happened. The person who
// did the action is never told about their own action, empty recipients are skipped,
// and a person who appears twice gets one alert.
func notify(ctx context.Context, tx *repositories.Store, tenantID, actorID uuid.UUID, alert Alert, recipients ...*uuid.UUID) error {
	seen := map[uuid.UUID]bool{actorID: true}
	var items []repositories.NewNotification
	for _, recipient := range recipients {
		if recipient == nil || seen[*recipient] {
			continue
		}
		seen[*recipient] = true
		items = append(items, repositories.NewNotification{
			UserID: *recipient, Type: alert.Type, Title: alert.Title, Message: alert.Message,
			EntityType: alert.EntityType, EntityID: alert.EntityID,
		})
	}
	return tx.Notifications.Create(ctx, tenantID, items)
}

// NotificationService lets people read their own alerts.
type NotificationService struct{ store *repositories.Store }

// NewNotificationService creates the service.
func NewNotificationService(store *repositories.Store) *NotificationService {
	return &NotificationService{store: store}
}

// NotificationList is a page of alerts and the number of unread ones.
type NotificationList struct {
	Page   Page[*ent.Notification]
	Unread int
}

// List returns the alerts of the user. There is no way to ask for another person's.
func (s *NotificationService) List(ctx context.Context, tenantID *uuid.UUID, userID uuid.UUID, unreadOnly bool, paging repositories.Paging) (NotificationList, error) {
	items, total, err := s.store.Notifications.List(ctx, tenantID, userID, unreadOnly, paging)
	if err != nil {
		return NotificationList{}, fmt.Errorf("list notifications: %w", err)
	}
	unread, err := s.store.Notifications.UnreadCount(ctx, tenantID, userID)
	if err != nil {
		return NotificationList{}, fmt.Errorf("count unread notifications: %w", err)
	}
	return NotificationList{Page: Page[*ent.Notification]{Items: items, Total: total}, Unread: unread}, nil
}

// UnreadCount is the number shown on the bell.
func (s *NotificationService) UnreadCount(ctx context.Context, tenantID *uuid.UUID, userID uuid.UUID) (int, error) {
	count, err := s.store.Notifications.UnreadCount(ctx, tenantID, userID)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return count, nil
}

// MarkRead marks one alert as read. An alert of somebody else answers "not found".
func (s *NotificationService) MarkRead(ctx context.Context, tenantID *uuid.UUID, userID, id uuid.UUID) error {
	exists, err := s.store.Notifications.Exists(ctx, tenantID, userID, id)
	if err != nil {
		return fmt.Errorf("find notification: %w", err)
	}
	if !exists {
		return apperror.NotFound("This notification does not exist.")
	}
	if err := s.store.Notifications.MarkRead(ctx, tenantID, userID, id); err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	return nil
}

// MarkAllRead marks all alerts of the user as read.
func (s *NotificationService) MarkAllRead(ctx context.Context, tenantID *uuid.UUID, userID uuid.UUID) error {
	if err := s.store.Notifications.MarkAllRead(ctx, tenantID, userID); err != nil {
		return fmt.Errorf("mark notifications read: %w", err)
	}
	return nil
}
