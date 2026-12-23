package dto

import (
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// UpdateOrganizationRequest edits the company profile. The code cannot be changed, and
// there is no tenant field: the organization is always the administrator's own.
type UpdateOrganizationRequest struct {
	Name         string `json:"name" binding:"required,notblank,max=150"`
	ContactName  string `json:"contactName" binding:"required,notblank,max=100"`
	ContactEmail string `json:"contactEmail" binding:"required,email,max=254"`
	ContactPhone string `json:"contactPhone" binding:"max=30"`
	Address      string `json:"address" binding:"max=300"`
	Website      string `json:"website" binding:"omitempty,url,max=200" example:"https://acme.example"`
}

// UserListQuery filters and sorts the user list.
type UserListQuery struct {
	PageQuery
	Search    string `form:"search" binding:"max=100"`
	Role      string `form:"role" binding:"omitempty,oneof=org_admin project_manager team_member"`
	Status    string `form:"status" binding:"omitempty,oneof=active inactive"`
	Sort      string `form:"sort,default=createdAt" binding:"oneof=name email role status createdAt"`
	Direction string `form:"direction,default=desc" binding:"oneof=asc desc"`
}

// AdminUserResponse is a user as the Organization Admin sees them. The password hash
// is not part of it.
type AdminUserResponse struct {
	ID          uuid.UUID            `json:"id"`
	FullName    string               `json:"fullName"`
	Email       string               `json:"email"`
	Role        domain.Role          `json:"role"`
	Status      domain.AccountStatus `json:"status"`
	JobTitle    string               `json:"jobTitle"`
	Phone       string               `json:"phone"`
	LastLoginAt *time.Time           `json:"lastLoginAt"`
	CreatedAt   time.Time            `json:"createdAt"`
}

// CreateUserRequest adds a user. The role cannot be the Super Admin, which belongs to
// no organization.
type CreateUserRequest struct {
	FullName string `json:"fullName" binding:"required,notblank,max=100"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Role     string `json:"role" binding:"required,oneof=org_admin project_manager team_member"`
	JobTitle string `json:"jobTitle" binding:"max=100"`
	Phone    string `json:"phone" binding:"max=30"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest changes a user. It has no password: that is a separate action.
type UpdateUserRequest struct {
	FullName string `json:"fullName" binding:"required,notblank,max=100"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Role     string `json:"role" binding:"required,oneof=org_admin project_manager team_member"`
	JobTitle string `json:"jobTitle" binding:"max=100"`
	Phone    string `json:"phone" binding:"max=30"`
}

// TenantAdminResponse is what a Super Admin sees of an administrator.
type TenantAdminResponse struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"fullName"`
	Email    string    `json:"email"`
}

// ResetPasswordRequest sets a new temporary password for a user.
type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

// PermissionsResponse lists everything that can be allowed, and what each role may do.
type PermissionsResponse struct {
	Available []string            `json:"available"`
	Roles     map[string][]string `json:"roles"`
}

// SetPermissionsRequest gives a role exactly these permissions.
type SetPermissionsRequest struct {
	Permissions []string `json:"permissions" binding:"required,dive,permission"`
}

// UpdateProfileRequest changes the logged-in user's own details.
type UpdateProfileRequest struct {
	FullName string `json:"fullName" binding:"required,notblank,max=100"`
	JobTitle string `json:"jobTitle" binding:"max=100"`
	Phone    string `json:"phone" binding:"max=30"`
}

// ChangePasswordRequest replaces the logged-in user's own password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,max=200"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

// UserPage names a page of users, because the API documentation cannot describe
// PageResponse[T] directly.
type UserPage = PageResponse[AdminUserResponse]
