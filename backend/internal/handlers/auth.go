package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// AuthHandler serves login, logout and the current user.
type AuthHandler struct{ auth *services.AuthService }

// NewAuthHandler creates the handler.
func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Login checks the email and password and returns a token.
//
//	@Summary	Sign in
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.LoginRequest	true	"Email and password"
//	@Success	200		{object}	dto.LoginResponse
//	@Failure	401		{object}	dto.ErrorResponse	"Wrong email or password"
//	@Failure	403		{object}	dto.ErrorResponse	"Account or organization is inactive"
//	@Failure	422		{object}	dto.ErrorResponse	"Invalid fields"
//	@Failure	429		{object}	dto.ErrorResponse	"Too many attempts"
//	@Router		/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.LoginRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}

	session, err := h.auth.Login(c.Request.Context(), services.LoginInput{
		Email:      request.Email,
		Password:   request.Password,
		Code:       request.Code,
		RememberMe: request.RememberMe,
		IPAddress:  c.ClientIP(),
	})
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
		User:      toUserResponse(session.Profile),
	})
}

// Logout ends all sessions of the user.
//
//	@Summary	Sign out on every device
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Success	204
//	@Failure	401	{object}	dto.ErrorResponse
//	@Router		/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	err := h.auth.Logout(c.Request.Context(), middleware.CurrentIdentity(c), c.ClientIP())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Me returns the logged-in user.
//
//	@Summary	Current user profile
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.UserResponse
//	@Failure	401	{object}	dto.ErrorResponse
//	@Router		/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	profile, err := h.auth.CurrentProfile(c.Request.Context(), middleware.CurrentIdentity(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(*profile))
}

// toUserResponse copies only the public fields, so the password hash stays here.
func toUserResponse(profile services.Profile) dto.UserResponse {
	user := profile.User
	response := dto.UserResponse{
		ID:          user.ID,
		FullName:    user.FullName,
		Email:       user.Email,
		Role:        user.Role,
		JobTitle:    user.JobTitle,
		Phone:       user.Phone,
		Permissions: profile.Permissions,

		TwoFactorEnabled: user.TotpEnabled,
	}
	if tenant := user.Edges.Tenant; tenant != nil {
		summary := toOrganizationSummary(tenant)
		response.Organization = &summary
	}
	return response
}

func toOrganizationSummary(tenant *ent.Tenant) dto.OrganizationSummary {
	return dto.OrganizationSummary{ID: tenant.ID, Name: tenant.Name, Code: tenant.Code}
}
