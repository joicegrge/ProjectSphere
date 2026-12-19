package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// PlatformHandler serves the Super Admin's pages about the whole platform.
type PlatformHandler struct {
	tenants  *services.TenantService
	settings *services.SettingsService
	activity *services.ActivityService
}

// NewPlatformHandler creates the handler.
func NewPlatformHandler(tenants *services.TenantService, settings *services.SettingsService, activity *services.ActivityService) *PlatformHandler {
	return &PlatformHandler{tenants: tenants, settings: settings, activity: activity}
}

// Totals returns the number of organizations on the platform.
//
//	@Summary	Number of organizations
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.TenantTotalsResponse
//	@Failure	403	{object}	dto.ErrorResponse	"Only for the Super Admin"
//	@Router		/platform/tenants/totals [get]
func (h *PlatformHandler) Totals(c *gin.Context) {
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

// ListTenants returns one page of organizations.
//
//	@Summary	List organizations
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.TenantListQuery	false	"Search, filter, sorting and paging"
//	@Success	200		{object}	dto.TenantPage
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/platform/tenants [get]
func (h *PlatformHandler) ListTenants(c *gin.Context) {
	var query dto.TenantListQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.tenants.List(c.Request.Context(), repositories.TenantFilter{
		Paging:     paging(query.PageQuery),
		Search:     query.Search,
		Status:     domain.AccountStatus(query.Status),
		SortBy:     query.Sort,
		Descending: query.Direction == "desc",
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, toTenantResponse))
}

// RegisterTenant creates an organization with its first administrator.
//
//	@Summary	Register an organization
//	@Tags		Platform
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.RegisterTenantRequest	true	"Organization and administrator"
//	@Success	201		{object}	dto.TenantResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	409		{object}	dto.ErrorResponse	"Code or email already used"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/platform/tenants [post]
func (h *PlatformHandler) RegisterTenant(c *gin.Context) {
	var request dto.RegisterTenantRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	tenant, err := h.tenants.Register(c.Request.Context(), actor(c), services.Registration(request))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toTenantResponse(tenant))
}

// SetTenantStatus activates or deactivates an organization.
//
//	@Summary	Activate or deactivate an organization
//	@Tags		Platform
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string				true	"Organization ID"
//	@Param		body	body		dto.StatusRequest	true	"New status"
//	@Success	200		{object}	dto.TenantResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	404		{object}	dto.ErrorResponse
//	@Router		/platform/tenants/{id}/status [patch]
func (h *PlatformHandler) SetTenantStatus(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.StatusRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	tenant, err := h.tenants.SetStatus(c.Request.Context(), actor(c), id, request.Status)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toTenantResponse(tenant))
}

// GetSettings returns the platform settings.
//
//	@Summary	Platform settings
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	dto.SettingsDTO
//	@Failure	403	{object}	dto.ErrorResponse
//	@Router		/platform/settings [get]
func (h *PlatformHandler) GetSettings(c *gin.Context) {
	settings, err := h.settings.Get(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.SettingsDTO(settings))
}

// UpdateSettings saves the platform settings.
//
//	@Summary	Change the platform settings
//	@Tags		Platform
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.SettingsDTO	true	"All settings"
//	@Success	200		{object}	dto.SettingsDTO
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/platform/settings [put]
func (h *PlatformHandler) UpdateSettings(c *gin.Context) {
	var request dto.SettingsDTO
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	settings, err := h.settings.Update(c.Request.Context(), actor(c), domain.Settings(request))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.SettingsDTO(settings))
}

// PublicInfo returns what the login page needs.
//
//	@Summary	Public platform information
//	@Tags		Platform
//	@Produce	json
//	@Success	200	{object}	dto.PublicInfoResponse
//	@Router		/public/info [get]
func (h *PlatformHandler) PublicInfo(c *gin.Context) {
	settings, err := h.settings.Get(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto.PublicInfoResponse{SupportEmail: settings.SupportEmail})
}

// Activity returns the history of the platform, without business activity.
//
//	@Summary	Platform activity
//	@Tags		Platform
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.ActivityQuery	false	"Category and paging"
//	@Success	200		{object}	dto.ActivityPage
//	@Failure	403		{object}	dto.ErrorResponse
//	@Router		/platform/activity [get]
func (h *PlatformHandler) Activity(c *gin.Context) {
	var query dto.ActivityQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.activity.Platform(c.Request.Context(), query.Category, paging(query.PageQuery))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, toActivityResponse))
}

func toTenantResponse(tenant *ent.Tenant) dto.TenantResponse {
	return dto.TenantResponse{
		OrganizationSummary: toOrganizationSummary(tenant),
		ContactName:         tenant.ContactName,
		ContactEmail:        tenant.ContactEmail,
		ContactPhone:        tenant.ContactPhone,
		Status:              tenant.Status,
		CreatedAt:           tenant.CreatedAt,
	}
}

// toActivityResponse hides the names of organization members. The Super Admin sees
// that something happened in an organization, but not which person did it.
func toActivityResponse(entry *ent.AuditLog) dto.ActivityResponse {
	response := dto.ActivityResponse{
		ID: entry.ID, Action: entry.Action, CreatedAt: entry.CreatedAt, Actor: "Not signed in",
	}
	if person := entry.Edges.Actor; person != nil {
		response.Actor = "Organization member"
		if person.TenantID == nil {
			response.Actor = person.FullName
		}
	}
	if tenant := entry.Edges.Tenant; tenant != nil {
		response.Organization = tenant.Name
	}
	return response
}
