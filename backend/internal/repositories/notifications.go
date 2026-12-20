package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/notification"
)

// NotificationRepository reads and writes the in-app alerts. Every query names the
// organization AND the user, so one person can never read or change the alerts of another.
type NotificationRepository struct{ client *ent.Client }

// NewNotification is an alert for one person.
type NewNotification struct {
	UserID     uuid.UUID
	Type       string // e.g. "task.assigned"
	Title      string
	Message    string
	EntityType string // what the alert is about, e.g. "task"
	EntityID   uuid.UUID
}

// Create saves alerts. Nothing is saved for an empty list.
func (r *NotificationRepository) Create(ctx context.Context, tenantID uuid.UUID, items []NewNotification) error {
	if len(items) == 0 {
		return nil
	}
	builders := make([]*ent.NotificationCreate, len(items))
	for i, item := range items {
		builders[i] = r.client.Notification.Create().
			SetTenantID(tenantID).SetUserID(item.UserID).SetType(item.Type).
			SetTitle(item.Title).SetMessage(item.Message).
			SetEntityType(item.EntityType).SetEntityID(item.EntityID)
	}
	return r.client.Notification.CreateBulk(builders...).Exec(ctx)
}

// List returns one page of a person's alerts, newest first, and the total.
func (r *NotificationRepository) List(ctx context.Context, tenantID, userID uuid.UUID, unreadOnly bool, paging Paging) ([]*ent.Notification, int, error) {
	query := r.client.Notification.Query().Where(notification.TenantID(tenantID), notification.UserID(userID))
	if unreadOnly {
		query = query.Where(notification.ReadAtIsNil())
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := query.
		Order(ent.Desc(notification.FieldCreatedAt), ent.Desc(notification.FieldID)).
		Offset(paging.offset()).Limit(paging.PageSize).
		All(ctx)
	return items, total, err
}

// UnreadCount is the number on the bell.
func (r *NotificationRepository) UnreadCount(ctx context.Context, tenantID, userID uuid.UUID) (int, error) {
	return r.client.Notification.Query().
		Where(notification.TenantID(tenantID), notification.UserID(userID), notification.ReadAtIsNil()).
		Count(ctx)
}

// Exists tells whether the alert belongs to this person.
func (r *NotificationRepository) Exists(ctx context.Context, tenantID, userID, id uuid.UUID) (bool, error) {
	return r.client.Notification.Query().
		Where(notification.ID(id), notification.TenantID(tenantID), notification.UserID(userID)).
		Exist(ctx)
}

// MarkRead marks one alert as read. An alert that is already read keeps its first time.
func (r *NotificationRepository) MarkRead(ctx context.Context, tenantID, userID, id uuid.UUID) error {
	return r.client.Notification.Update().
		Where(notification.ID(id), notification.TenantID(tenantID), notification.UserID(userID), notification.ReadAtIsNil()).
		SetReadAt(time.Now()).Exec(ctx)
}

// MarkAllRead marks every unread alert of the person as read.
func (r *NotificationRepository) MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) error {
	return r.client.Notification.Update().
		Where(notification.TenantID(tenantID), notification.UserID(userID), notification.ReadAtIsNil()).
		SetReadAt(time.Now()).Exec(ctx)
}
