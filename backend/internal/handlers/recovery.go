package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/services"
)

// CreateRecoveryCode gives an administrator a new one-time recovery code.
//
//	@Summary	Create my recovery code (administrators)
//	@Tags		Authentication
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.RecoveryCodeRequest	true	"Current password"
//	@Success	200		{object}	dto.RecoveryCodeResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/auth/recovery-code [post]
func (h *AccountHandler) CreateRecoveryCode(c *gin.Context) {
	var request dto.RecoveryCodeRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	code, err := h.account.CreateRecoveryCode(c.Request.Context(), actor(c), request.CurrentPassword)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, dto.RecoveryCodeResponse{Code: code})
}

// Recover sets a new password with a recovery code. No login is needed.
//
//	@Summary	Reset a forgotten password with a recovery code
//	@Tags		Authentication
//	@Accept		json
//	@Param		body	body	dto.RecoverRequest	true	"Email, code and new password"
//	@Success	204
//	@Failure	422	{object}	dto.ErrorResponse
//	@Failure	429	{object}	dto.ErrorResponse
//	@Router		/auth/recover [post]
func (h *AccountHandler) Recover(c *gin.Context) {
	var request dto.RecoverRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.auth.Recover(c.Request.Context(), services.RecoveryInput{
		Email: request.Email, Code: request.Code, NewPassword: request.NewPassword, IPAddress: c.ClientIP(),
	}))
}
