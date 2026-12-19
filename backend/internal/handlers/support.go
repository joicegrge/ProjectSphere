package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// SupportHandler serves both sides of support access: the Super Admin who asks, and
// the Organization Admin who decides.
type SupportHandler struct{ support *services.SupportService }

// NewSupportHandler creates the handler.
func NewSupportHandler(support *services.SupportService) *SupportHandler {
	return &SupportHandler{support: support}
}

// --- Super Admin ---

// Request asks an organization for access.
//
//	@Summary	Request support access
//	@Tags		Support access
//	@Security	BearerAuth
//	@Accept		json
//	@Param		body	body	dto.SupportRequest	true	"Organization and reason"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse	"Already requested, or organization inactive"
//	@Router		/platform/support-access [post]
func (h *SupportHandler) Request(c *gin.Context) {
	var request dto.SupportRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.support.Request(c.Request.Context(), actor(c), request.OrganizationID, request.Reason))
}

// ListOwn returns the Super Admin's own requests.
//
//	@Summary	My support access requests
//	@Tags		Support access
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.PageQuery	false	"Paging"
//	@Success	200		{object}	dto.SupportGrantPage
//	@Router		/platform/support-access [get]
func (h *SupportHandler) ListOwn(c *gin.Context) {
	var query dto.PageQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.support.ListOwn(c.Request.Context(), actor(c), paging(query))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query, toSupportGrantResponse))
}

// End withdraws a request or finishes an access.
//
//	@Summary	End my support access
//	@Tags		Support access
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Request ID"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse
//	@Router		/platform/support-access/{id}/end [post]
func (h *SupportHandler) End(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.support.End(c.Request.Context(), actor(c), id))
}

// View returns the read-only view of an organization that approved access.
//
//	@Summary	View an organization with approved access
//	@Tags		Support access
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Request ID"
//	@Success	200	{object}	dto.SupportViewResponse
//	@Failure	403	{object}	dto.ErrorResponse	"Not approved, expired or ended"
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/platform/support-access/{id}/workspace [get]
func (h *SupportHandler) View(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.support.View(c.Request.Context(), actor(c), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := dto.SupportViewResponse{
		Organization: toOrganizationSummary(view.Grant.Edges.Tenant),
		ExpiresAt:    *view.Grant.ExpiresAt,
		Users:        view.Users,
		Projects:     view.Projects,
		Tasks:        view.Tasks,
		Newest:       make([]dto.SupportProjectResponse, len(view.NewestProjects)),
	}
	for i, project := range view.NewestProjects {
		response.Newest[i] = dto.SupportProjectResponse{
			ID: project.ID, Name: project.Name, Status: project.Status, Priority: project.Priority,
		}
	}
	c.JSON(http.StatusOK, response)
}

// --- Organization Admin ---

// ListForTenant returns the requests that the organization received.
//
//	@Summary	Support access requests for my organization
//	@Tags		Support access
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.PageQuery	false	"Paging"
//	@Success	200		{object}	dto.SupportGrantPage
//	@Failure	403		{object}	dto.ErrorResponse	"Only for the Organization Admin"
//	@Router		/support-access [get]
func (h *SupportHandler) ListForTenant(c *gin.Context) {
	var query dto.PageQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.support.ListForTenant(c.Request.Context(), middleware.CurrentTenantID(c), paging(query))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query, toSupportGrantResponse))
}

// Approve gives access for some hours.
//
//	@Summary	Approve a support access request
//	@Tags		Support access
//	@Security	BearerAuth
//	@Accept		json
//	@Param		id		path	string						true	"Request ID"
//	@Param		body	body	dto.ApproveSupportRequest	true	"Duration: 1, 4, 24 or 72 hours"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse
//	@Router		/support-access/{id}/approve [post]
func (h *SupportHandler) Approve(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.ApproveSupportRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.support.Approve(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, request.Hours))
}

// Reject refuses a request.
//
//	@Summary	Reject a support access request
//	@Tags		Support access
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Request ID"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse
//	@Router		/support-access/{id}/reject [post]
func (h *SupportHandler) Reject(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.support.Reject(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

// Revoke ends an approved access early.
//
//	@Summary	End an approved support access
//	@Tags		Support access
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Request ID"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse
//	@Router		/support-access/{id}/revoke [post]
func (h *SupportHandler) Revoke(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.support.Revoke(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

// finish answers requests that return no data: 204 on success, else the error.
func finish(c *gin.Context, err error) {
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func toSupportGrantResponse(grant *ent.SupportAccessGrant) dto.SupportGrantResponse {
	response := dto.SupportGrantResponse{
		ID:        grant.ID,
		Reason:    grant.Reason,
		Status:    services.SupportStatus(grant),
		CreatedAt: grant.CreatedAt,
		ExpiresAt: grant.ExpiresAt,
	}
	if tenant := grant.Edges.Tenant; tenant != nil {
		response.Organization = toOrganizationSummary(tenant)
	}
	if person := grant.Edges.RequestedBy; person != nil {
		response.RequestedBy = person.FullName
	}
	return response
}
