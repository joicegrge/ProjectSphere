package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"net/http"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/dto"
)

// ListAdmins returns the administrators of an organization, for a password reset.
//
//	@Summary	Administrators of an organization
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Organization ID"
//	@Success	200	{array}		dto.TenantAdminResponse
//	@Failure	403	{object}	dto.ErrorResponse	"Only for the Super Admin"
//	@Router		/platform/tenants/{id}/admins [get]
func (h *UserHandler) ListAdmins(c *gin.Context) {
	tenantID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	admins, err := h.users.Admins(c.Request.Context(), tenantID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response := make([]dto.TenantAdminResponse, 0, len(admins))
	for _, admin := range admins {
		response = append(response, dto.TenantAdminResponse{ID: admin.ID, FullName: admin.FullName, Email: admin.Email})
	}
	c.JSON(http.StatusOK, response)
}

// ResetAdminPassword sets a new temporary password for an organization administrator.
//
//	@Summary	Reset the password of an Organization Admin
//	@Tags		Platform
//	@Security	BearerAuth
//	@Accept		json
//	@Param		id		path	string						true	"Organization ID"
//	@Param		userId	path	string						true	"Administrator ID"
//	@Param		body	body	dto.ResetPasswordRequest	true	"The new temporary password"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	422	{object}	dto.ErrorResponse
//	@Router		/platform/tenants/{id}/admins/{userId}/password [post]
func (h *UserHandler) ResetAdminPassword(c *gin.Context) {
	tenantID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		_ = c.Error(apperror.NotFound("This administrator does not exist."))
		return
	}
	var request dto.ResetPasswordRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	// The organization is chosen in the address here, which only a Super Admin can reach.
	finish(c, h.users.ResetAdminPassword(c.Request.Context(), actor(c), tenantID, userID, request.Password))
}
