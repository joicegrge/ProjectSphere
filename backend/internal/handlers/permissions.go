package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// PermissionHandler serves the role permissions of an organization.
type PermissionHandler struct{ permissions *services.PermissionService }

// NewPermissionHandler creates the handler.
func NewPermissionHandler(permissions *services.PermissionService) *PermissionHandler {
	return &PermissionHandler{permissions: permissions}
}

// Get returns what every configurable role may do.
//
//	@Summary	Permissions of the roles of my organization
//	@Tags		Permissions
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.PermissionsResponse
//	@Failure	403	{object}	dto.ErrorResponse	"Only for the Organization Admin"
//	@Router		/permissions [get]
func (h *PermissionHandler) Get(c *gin.Context) {
	matrix, err := h.permissions.Get(c.Request.Context(), middleware.CurrentTenantID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := dto.PermissionsResponse{
		Available: domain.Permission("").Values(),
		Roles:     make(map[string][]string, len(matrix)),
	}
	for role, permissions := range matrix {
		response.Roles[string(role)] = permissionNames(permissions)
	}
	c.JSON(http.StatusOK, response)
}

// Set gives one role exactly the listed permissions.
//
//	@Summary	Change the permissions of a role
//	@Tags		Permissions
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		role	path		string						true	"project_manager or team_member"
//	@Param		body	body		dto.SetPermissionsRequest	true	"The permissions the role gets"
//	@Success	200		{array}		string
//	@Failure	404		{object}	dto.ErrorResponse	"The Organization Admin role cannot be configured"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/permissions/{role} [put]
func (h *PermissionHandler) Set(c *gin.Context) {
	var request dto.SetPermissionsRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	wanted := make([]domain.Permission, len(request.Permissions))
	for i, name := range request.Permissions {
		wanted[i] = domain.Permission(name)
	}

	saved, err := h.permissions.Set(c.Request.Context(), actor(c), middleware.CurrentTenantID(c),
		domain.Role(c.Param("role")), wanted)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, permissionNames(saved))
}

func permissionNames(permissions []domain.Permission) []string {
	names := make([]string, len(permissions)) // never nil, so JSON shows [] and not null
	for i, permission := range permissions {
		names[i] = string(permission)
	}
	return names
}
