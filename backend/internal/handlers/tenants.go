package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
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
	c.JSON(http.StatusOK, dto.OrganizationResponse{
		OrganizationSummary: toOrganizationSummary(tenant),
		ContactName:         tenant.ContactName,
		ContactEmail:        tenant.ContactEmail,
		ContactPhone:        tenant.ContactPhone,
		Address:             tenant.Address,
		Website:             tenant.Website,
	})
}

// Totals returns the number of organizations on the platform.
//
//	@Summary	Number of organizations
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.TenantTotalsResponse
//	@Failure	401	{object}	dto.ErrorResponse
//	@Failure	403	{object}	dto.ErrorResponse	"Only for the Super Admin"
//	@Router		/platform/tenants/totals [get]
func (h *TenantHandler) Totals(c *gin.Context) {
	totals, err := h.tenants.Totals(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.TenantTotalsResponse{
		Total:    totals.Active + totals.Inactive,
		Active:   totals.Active,
		Inactive: totals.Inactive,
	})
}
