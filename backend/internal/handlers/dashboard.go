package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// DashboardHandler serves the start page numbers.
type DashboardHandler struct{ dashboard *services.DashboardService }

// NewDashboardHandler creates the handler.
func NewDashboardHandler(dashboard *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

// Get returns the dashboard of the logged-in user.
//
//	@Summary		Dashboard
//	@Description	Counts, overdue tasks, project progress and recent activity, limited to what the user may see.
//	@Tags			Dashboard
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	dto.DashboardResponse
//	@Router			/dashboard [get]
func (h *DashboardHandler) Get(c *gin.Context) {
	data, err := h.dashboard.Get(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := dto.DashboardResponse{
		ProjectsByStatus: map[string]int{},
		TasksByStatus:    map[string]int{},
		MyTasksByStatus:  map[string]int{},
		OverdueTotal:     data.OverdueTotal,
		OverdueTasks:     make([]dto.TaskResponse, len(data.OverdueTasks)),
		ActiveProjects:   make([]dto.ProjectResponse, len(data.ActiveProjects)),
	}
	// Every status is listed, also with 0, so the page needs no special cases.
	for _, status := range domain.ProjectStatuses() {
		response.ProjectsByStatus[string(status)] = data.ProjectsByStatus[status]
	}
	for _, status := range domain.TaskStatuses() {
		response.TasksByStatus[string(status)] = data.TasksByStatus[status]
		response.MyTasksByStatus[string(status)] = data.MyTasksByStatus[status]
	}
	for i, view := range data.OverdueTasks {
		response.OverdueTasks[i] = toTaskResponse(view)
	}
	for i, item := range data.ActiveProjects {
		response.ActiveProjects[i] = toProjectResponse(item.Project, item.Counts)
	}
	if data.CanSeeActivity {
		response.RecentActivity = make([]dto.AuditEntryResponse, len(data.RecentActivity))
		for i, entry := range data.RecentActivity {
			response.RecentActivity[i] = toAuditEntryResponse(entry)
		}
	}
	c.JSON(http.StatusOK, response)
}
