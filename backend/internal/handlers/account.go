package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// AccountHandler serves the logged-in user's own details and password.
type AccountHandler struct {
	account *services.AccountService
	auth    *services.AuthService
}

// NewAccountHandler creates the handler.
func NewAccountHandler(account *services.AccountService, auth *services.AuthService) *AccountHandler {
	return &AccountHandler{account: account, auth: auth}
}

// UpdateMe changes the user's own name, job title and phone.
//
//	@Summary	Edit my profile
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.UpdateProfileRequest	true	"My details"
//	@Success	200		{object}	dto.UserResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/auth/me [put]
func (h *AccountHandler) UpdateMe(c *gin.Context) {
	var request dto.UpdateProfileRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	ctx := c.Request.Context()
	err := h.account.UpdateProfile(ctx, actor(c), services.OwnProfile(request))
	if err != nil {
		_ = c.Error(err)
		return
	}

	profile, err := h.auth.CurrentProfile(ctx, middleware.CurrentIdentity(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(*profile))
}

// ChangePassword replaces the user's own password. All sessions end afterwards.
//
//	@Summary	Change my password
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Param		body	body	dto.ChangePasswordRequest	true	"Current and new password"
//	@Success	204
//	@Failure	422	{object}	dto.ErrorResponse	"Wrong current password, or a weak new one"
//	@Failure	429	{object}	dto.ErrorResponse
//	@Router		/auth/change-password [post]
func (h *AccountHandler) ChangePassword(c *gin.Context) {
	var request dto.ChangePasswordRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.account.ChangePassword(c.Request.Context(), actor(c), request.CurrentPassword, request.NewPassword))
}
