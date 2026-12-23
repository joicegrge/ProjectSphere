package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// NotificationHandler serves the alerts of the logged-in user.
type NotificationHandler struct{ notifications *services.NotificationService }

// NewNotificationHandler creates the handler.
func NewNotificationHandler(notifications *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

// List returns the alerts of the user, newest first.
//
//	@Summary	My notifications
//	@Tags		Notifications
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.NotificationQuery	false	"Paging and filter"
//	@Success	200		{object}	dto.NotificationListResponse
//	@Router		/notifications [get]
func (h *NotificationHandler) List(c *gin.Context) {
	var query dto.NotificationQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	identity := middleware.CurrentIdentity(c)
	list, err := h.notifications.List(c.Request.Context(), identity.TenantID, identity.UserID, query.Unread, paging(query.PageQuery))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.NotificationListResponse{
		PageResponse: pageResponse(list.Page, query.PageQuery, toNotificationResponse),
		Unread:       list.Unread,
	})
}

// UnreadCount returns the number on the bell.
//
//	@Summary	Number of unread notifications
//	@Tags		Notifications
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.UnreadCountResponse
//	@Router		/notifications/unread-count [get]
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	count, err := h.notifications.UnreadCount(c.Request.Context(), middleware.CurrentIdentity(c).TenantID, middleware.CurrentIdentity(c).UserID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.UnreadCountResponse{Unread: count})
}

// MarkRead marks one alert as read.
//
//	@Summary	Mark a notification as read
//	@Tags		Notifications
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Notification ID"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/notifications/{id}/read [post]
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.notifications.MarkRead(c.Request.Context(), middleware.CurrentIdentity(c).TenantID, middleware.CurrentIdentity(c).UserID, id))
}

// MarkAllRead marks all alerts of the user as read.
//
//	@Summary	Mark all notifications as read
//	@Tags		Notifications
//	@Security	BearerAuth
//	@Success	204
//	@Router		/notifications/read-all [post]
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	finish(c, h.notifications.MarkAllRead(c.Request.Context(), middleware.CurrentIdentity(c).TenantID, middleware.CurrentIdentity(c).UserID))
}

func toNotificationResponse(item *ent.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID: item.ID, Type: item.Type, Title: item.Title, Message: item.Message,
		EntityType: item.EntityType, EntityID: item.EntityID,
		Read: item.ReadAt != nil, CreatedAt: item.CreatedAt,
	}
}

// AuditHandler serves the history of the organization.
type AuditHandler struct{ audit *services.AuditService }

// NewAuditHandler creates the handler.
func NewAuditHandler(audit *services.AuditService) *AuditHandler { return &AuditHandler{audit: audit} }

// List returns the history of the organization, newest first.
//
//	@Summary		Audit log of the organization
//	@Description	Needs the permission audit.view.
//	@Tags			Audit log
//	@Security		BearerAuth
//	@Produce		json
//	@Param			query	query		dto.AuditQuery	false	"Paging and filters"
//	@Success		200		{object}	dto.AuditPage
//	@Failure		403		{object}	dto.ErrorResponse
//	@Router			/audit-logs [get]
func (h *AuditHandler) List(c *gin.Context) {
	var query dto.AuditQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	var actorID *uuid.UUID
	if query.ActorID != "" {
		parsed, err := uuid.Parse(query.ActorID)
		if err != nil {
			_ = c.Error(err)
			return
		}
		actorID = &parsed
	}
	page, err := h.audit.List(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), query.Category, actorID, paging(query.PageQuery))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, toAuditEntryResponse))
}

func toAuditEntryResponse(entry *ent.AuditLog) dto.AuditEntryResponse {
	response := dto.AuditEntryResponse{
		ID: entry.ID, Action: entry.Action, Actor: "Not signed in", EntityType: entry.EntityType,
		EntityID: entry.EntityID, Details: entry.Details, IPAddress: entry.IPAddress, CreatedAt: entry.CreatedAt,
	}
	if person := entry.Edges.Actor; person != nil {
		response.Actor = person.FullName
	}
	return response
}
