package dto

import (
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// TenantListQuery filters and sorts the organization list.
type TenantListQuery struct {
	PageQuery
	Search    string `form:"search" binding:"max=100"`
	Status    string `form:"status" binding:"omitempty,oneof=active inactive"`
	Sort      string `form:"sort,default=createdAt" binding:"oneof=name status createdAt"`
	Direction string `form:"direction,default=desc" binding:"oneof=asc desc"`
}

// TenantResponse is an organization in the Super Admin's list.
type TenantResponse struct {
	OrganizationSummary
	ContactName  string               `json:"contactName"`
	ContactEmail string               `json:"contactEmail"`
	ContactPhone string               `json:"contactPhone"`
	Status       domain.AccountStatus `json:"status"`
	CreatedAt    time.Time            `json:"createdAt"`
}

// RegisterTenantRequest creates an organization and its first administrator.
type RegisterTenantRequest struct {
	Name          string `json:"name" binding:"required,notblank,max=150"`
	Code          string `json:"code" binding:"required,max=50,tenantcode" example:"acme-labs"`
	ContactPhone  string `json:"contactPhone" binding:"max=30"`
	AdminName     string `json:"adminName" binding:"required,notblank,max=100"`
	AdminEmail    string `json:"adminEmail" binding:"required,email,max=254"`
	AdminPassword string `json:"adminPassword" binding:"required"`
}

// StatusRequest activates or deactivates an organization or a user.
type StatusRequest struct {
	Status domain.AccountStatus `json:"status" binding:"required,oneof=active inactive"`
}

// SettingsDTO holds the platform settings, for reading and for saving.
type SettingsDTO struct {
	SupportEmail string `json:"supportEmail" binding:"required,email,max=254"`
	MaxUploadMB  int    `json:"maxUploadMb" binding:"required,min=1,max=50"`
	SessionHours int    `json:"sessionHours" binding:"required,min=1,max=24"`
}

// PublicInfoResponse is shown before login, so it contains nothing private.
type PublicInfoResponse struct {
	SupportEmail string `json:"supportEmail"`
}

// ActivityQuery filters the platform activity.
type ActivityQuery struct {
	PageQuery
	Category string `form:"category" binding:"omitempty,oneof=organizations sign_ins support settings"`
}

// ActivityResponse is one entry of the platform activity.
type ActivityResponse struct {
	ID           uuid.UUID `json:"id"`
	Action       string    `json:"action" example:"tenant.created"`
	Actor        string    `json:"actor"`
	Organization string    `json:"organization"` // empty for platform actions
	CreatedAt    time.Time `json:"createdAt"`
}

// SupportRequest asks an organization for access.
type SupportRequest struct {
	OrganizationID uuid.UUID `json:"organizationId" binding:"required"`
	Reason         string    `json:"reason" binding:"required,notblank,max=500"`
}

// ApproveSupportRequest says how long the access lasts.
type ApproveSupportRequest struct {
	Hours int `json:"hours" binding:"required,oneof=1 4 24 72"`
}

// SupportGrantResponse is one request for support access.
type SupportGrantResponse struct {
	ID           uuid.UUID           `json:"id"`
	Organization OrganizationSummary `json:"organization"`
	RequestedBy  string              `json:"requestedBy"`
	Reason       string              `json:"reason"`
	Status       string              `json:"status" enums:"pending,approved,rejected,revoked,expired"`
	CreatedAt    time.Time           `json:"createdAt"`
	ExpiresAt    *time.Time          `json:"expiresAt"`
}

// SupportViewResponse is the read-only view of an organization for support.
type SupportViewResponse struct {
	Organization OrganizationSummary      `json:"organization"`
	ExpiresAt    time.Time                `json:"expiresAt"`
	Users        int                      `json:"users"`
	Projects     int                      `json:"projects"`
	Tasks        int                      `json:"tasks"`
	Newest       []SupportProjectResponse `json:"newestProjects"`
}

// SupportProjectResponse is a project in the support view.
type SupportProjectResponse struct {
	ID       uuid.UUID            `json:"id"`
	Name     string               `json:"name"`
	Status   domain.ProjectStatus `json:"status"`
	Priority domain.Priority      `json:"priority"`
}
