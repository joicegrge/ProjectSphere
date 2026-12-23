package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/dto"
)

// SetupTwoFactor creates the secret for an authenticator app.
//
//	@Summary	Set up two-factor sign-in (administrators)
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.TwoFactorSetupRequest	true	"Current password"
//	@Success	200		{object}	dto.TwoFactorSetupResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/auth/2fa/setup [post]
func (h *AccountHandler) SetupTwoFactor(c *gin.Context) {
	var request dto.TwoFactorSetupRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	setup, err := h.account.SetupTwoFactor(c.Request.Context(), actor(c), request.CurrentPassword)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, dto.TwoFactorSetupResponse(*setup))
}

// EnableTwoFactor switch two-factor sign-in on.
//
//	@Summary	Switch two-factor sign-in on
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Param		body	body	dto.TwoFactorEnableRequest	true	"Details"
//	@Success	204
//	@Failure	422	{object}	dto.ErrorResponse
//	@Router		/auth/2fa/enable [post]
func (h *AccountHandler) EnableTwoFactor(c *gin.Context) {
	var request dto.TwoFactorEnableRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.account.EnableTwoFactor(c.Request.Context(), actor(c), request.Code))
}

// DisableTwoFactor switch two-factor sign-in off.
//
//	@Summary	Switch two-factor sign-in off
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Param		body	body	dto.TwoFactorDisableRequest	true	"Details"
//	@Success	204
//	@Failure	422	{object}	dto.ErrorResponse
//	@Router		/auth/2fa/disable [post]
func (h *AccountHandler) DisableTwoFactor(c *gin.Context) {
	var request dto.TwoFactorDisableRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.account.DisableTwoFactor(c.Request.Context(), actor(c), request.CurrentPassword, request.Code))
}
