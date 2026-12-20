package dto

import (
	"time"

	"github.com/google/uuid"
)

// NotificationQuery lists the alerts of the logged-in user.
type NotificationQuery struct {
	PageQuery
	Unread bool `form:"unread"`
}

// NotificationResponse is one alert.
type NotificationResponse struct {
	ID         uuid.UUID  `json:"id"`
	Type       string     `json:"type" example:"task.assigned"`
	Title      string     `json:"title"`
	Message    string     `json:"message"`
	EntityType string     `json:"entityType" example:"task"`
	EntityID   *uuid.UUID `json:"entityId"`
	Read       bool       `json:"read"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// NotificationListResponse is a page of alerts and the number of unread ones.
type NotificationListResponse struct {
	PageResponse[NotificationResponse]
	Unread int `json:"unread"`
}

// UnreadCountResponse is the number on the bell.
type UnreadCountResponse struct {
	Unread int `json:"unread"`
}

// AuditQuery filters the history of the organization.
type AuditQuery struct {
	PageQuery
	Category string `form:"category" binding:"omitempty,oneof=sign_ins users projects tasks comments files settings permissions"`
	ActorID  string `form:"actorId" binding:"omitempty,uuid"`
}

// AuditEntryResponse is one entry of the history of an organization.
type AuditEntryResponse struct {
	ID         uuid.UUID      `json:"id"`
	Action     string         `json:"action" example:"task.created"`
	Actor      string         `json:"actor"` // a name, or "Not signed in"
	EntityType string         `json:"entityType"`
	EntityID   *uuid.UUID     `json:"entityId"`
	Details    map[string]any `json:"details"`
	IPAddress  string         `json:"ipAddress"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// AuditPage names a page of history for the API documentation.
type AuditPage = PageResponse[AuditEntryResponse]

// DashboardResponse is the start page of an organization member.
type DashboardResponse struct {
	// Counts by status. A status without items is present with 0.
	ProjectsByStatus map[string]int `json:"projectsByStatus"`
	TasksByStatus    map[string]int `json:"tasksByStatus"`
	MyTasksByStatus  map[string]int `json:"myTasksByStatus"`
	OverdueTotal     int            `json:"overdueTotal"`
	OverdueTasks     []TaskResponse `json:"overdueTasks"`
	// Active projects with their progress, the ones ending first.
	ActiveProjects []ProjectResponse `json:"activeProjects"`
	// Left out (null) for people who may not read the audit log.
	RecentActivity []AuditEntryResponse `json:"recentActivity"`
}
