package dto

import (
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// LoginRequest is the body of POST /auth/login. There is no tenant field, because
// the backend finds the tenant from the user's account.
type LoginRequest struct {
	Email      string `json:"email" binding:"required,email,max=254" example:"admin@acme.test"`
	Password   string `json:"password" binding:"required,max=200"`
	RememberMe bool   `json:"rememberMe"`
	// Needed only when two-factor sign-in is on.
	Code string `json:"code" binding:"max=10"`
}

// LoginResponse contains the token and the user it belongs to.
type LoginResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expiresAt"`
	User      UserResponse `json:"user"`
}

// UserResponse is the profile of the logged-in user.
type UserResponse struct {
	ID               uuid.UUID            `json:"id"`
	FullName         string               `json:"fullName"`
	Email            string               `json:"email"`
	Role             domain.Role          `json:"role"`
	JobTitle         string               `json:"jobTitle"`
	Phone            string               `json:"phone"`
	TwoFactorEnabled bool                 `json:"twoFactorEnabled"`
	Permissions      []domain.Permission  `json:"permissions"`
	Organization     *OrganizationSummary `json:"organization"` // null for a Super Admin
}

// OrganizationSummary is the short form of an organization.
type OrganizationSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

// OrganizationResponse is the full company profile.
type OrganizationResponse struct {
	OrganizationSummary
	ContactName  string `json:"contactName"`
	ContactEmail string `json:"contactEmail"`
	ContactPhone string `json:"contactPhone"`
	Address      string `json:"address"`
	Website      string `json:"website"`
}

// TenantTotalsResponse is the number of organizations on the platform.
type TenantTotalsResponse struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Inactive int `json:"inactive"`
}
