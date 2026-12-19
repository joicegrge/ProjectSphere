package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// TenantHandler serves organization data.
type TenantHandler struct{ tenants *services.TenantService }

// NewTenantHandler creates the handler.
func NewTenantHandler(tenants *services.TenantService) *TenantHandler {
	return &TenantHandler{tenants: tenants}
}

// Current returns the user's own organization. The request has no ID parameter, so
// there is nothing a user could change to reach another organization.
//
//	@Summary	My organization
//	@Tags		Organization
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.OrganizationResponse
//	@Failure	401	{object}	dto.ErrorResponse
//	@Failure	403	{object}	dto.ErrorResponse	"A Super Admin has no organization"
//	@Router		/organization [get]
func (h *TenantHandler) Current(c *gin.Context) {
	tenant, err := h.tenants.Current(c.Request.Context(), middleware.CurrentTenantID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toOrganizationResponse(tenant))
}

// Update saves the company profile of the administrator's own organization.
//
//	@Summary	Edit my organization
//	@Tags		Organization
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.UpdateOrganizationRequest	true	"The company profile"
//	@Success	200		{object}	dto.OrganizationResponse
//	@Failure	403		{object}	dto.ErrorResponse	"Only for the Organization Admin"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/organization [put]
func (h *TenantHandler) Update(c *gin.Context) {
	var request dto.UpdateOrganizationRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	tenant, err := h.tenants.UpdateCurrent(c.Request.Context(), actor(c), middleware.CurrentTenantID(c),
		repositories.TenantProfile{
			Name: request.Name, ContactName: request.ContactName, ContactEmail: request.ContactEmail,
			ContactPhone: request.ContactPhone, Address: request.Address, Website: request.Website,
		})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toOrganizationResponse(tenant))
}

func toOrganizationResponse(tenant *ent.Tenant) dto.OrganizationResponse {
	return dto.OrganizationResponse{
		OrganizationSummary: toOrganizationSummary(tenant),
		ContactName:         tenant.ContactName,
		ContactEmail:        tenant.ContactEmail,
		ContactPhone:        tenant.ContactPhone,
		Address:             tenant.Address,
		Website:             tenant.Website,
	}
}
