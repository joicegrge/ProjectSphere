package handlers

import (
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// directoryLimit is the largest number of people that a picker receives.
const directoryLimit = 50

// ProjectHandler serves the projects of the logged-in user's organization. The
// organization always comes from the login (CurrentTenantID), never from the request.
type ProjectHandler struct {
	projects *services.ProjectService
	users    *services.UserService
}

// NewProjectHandler creates the handler.
func NewProjectHandler(projects *services.ProjectService, users *services.UserService) *ProjectHandler {
	return &ProjectHandler{projects: projects, users: users}
}

// List returns one page of the projects that the user may see.
//
//	@Summary	List projects
//	@Description	The Organization Admin sees every project. Everybody else sees the projects they manage or belong to.
//	@Tags		Projects
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.ProjectListQuery	false	"Search, filters, sorting and paging"
//	@Success	200		{object}	dto.ProjectPage
//	@Failure	403		{object}	dto.ErrorResponse
//	@Router		/projects [get]
func (h *ProjectHandler) List(c *gin.Context) {
	var query dto.ProjectListQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.projects.List(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c),
		repositories.ProjectFilter{
			Paging:     paging(query.PageQuery),
			Search:     query.Search,
			Status:     domain.ProjectStatus(query.Status),
			Priority:   domain.Priority(query.Priority),
			SortBy:     query.Sort,
			Descending: query.Direction == "desc",
		})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, func(item services.ProjectSummary) dto.ProjectResponse {
		return toProjectResponse(item.Project, item.Counts)
	}))
}

// Get returns one project with its members.
//
//	@Summary	Show a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Project ID"
//	@Success	200	{object}	dto.ProjectDetailResponse
//	@Failure	404	{object}	dto.ErrorResponse	"Not found, or not visible to this user"
//	@Router		/projects/{id} [get]
func (h *ProjectHandler) Get(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	detail, err := h.projects.Get(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toProjectDetailResponse(detail))
}

// Create adds a project.
//
//	@Summary	Create a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.ProjectRequest	true	"The project"
//	@Success	201		{object}	dto.ProjectDetailResponse
//	@Failure	403		{object}	dto.ErrorResponse	"No permission, or a manager other than yourself"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/projects [post]
func (h *ProjectHandler) Create(c *gin.Context) {
	input, ok := bindProject(c)
	if !ok {
		return
	}
	detail, err := h.projects.Create(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), input)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toProjectDetailResponse(detail))
}

// Update changes a project.
//
//	@Summary	Edit a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string				true	"Project ID"
//	@Param		body	body		dto.ProjectRequest	true	"The project"
//	@Success	200		{object}	dto.ProjectDetailResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	404		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/projects/{id} [put]
func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	input, ok := bindProject(c)
	if !ok {
		return
	}
	detail, err := h.projects.Update(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, input)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toProjectDetailResponse(detail))
}

// Delete removes a project with its tasks.
//
//	@Summary	Delete a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Project ID"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/projects/{id} [delete]
func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.projects.Delete(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

// AddMember adds a person to a project.
//
//	@Summary	Add a member to a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Accept		json
//	@Param		id		path	string				true	"Project ID"
//	@Param		body	body	dto.AddMemberRequest	true	"The person"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	409	{object}	dto.ErrorResponse	"Already a member, or the manager"
//	@Router		/projects/{id}/members [post]
func (h *ProjectHandler) AddMember(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.AddMemberRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	userID, _ := uuid.Parse(request.UserID) // the validator has checked the format
	finish(c, h.projects.AddMember(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, userID))
}

// RemoveMember takes a person out of a project.
//
//	@Summary	Remove a member from a project
//	@Tags		Projects
//	@Security	BearerAuth
//	@Param		id		path	string	true	"Project ID"
//	@Param		userId	path	string	true	"User ID"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/projects/{id}/members/{userId} [delete]
func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		_ = c.Error(apperror.NotFound("This person is not a member of the project."))
		return
	}
	finish(c, h.projects.RemoveMember(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, userID))
}

// People returns the active people of the organization, for choosing a manager, a
// member or an assignee.
//
//	@Summary	The people of my organization
//	@Tags		People
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.DirectoryQuery	false	"Search and role"
//	@Success	200		{array}		dto.PersonResponse
//	@Router		/people [get]
func (h *ProjectHandler) People(c *gin.Context) {
	var query dto.DirectoryQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	people, err := h.users.Directory(c.Request.Context(), middleware.CurrentTenantID(c), query.Search,
		domain.Role(query.Role), directoryLimit)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response := make([]dto.PersonResponse, len(people)) // never nil, so JSON shows []
	for i, person := range people {
		response[i] = toPersonResponse(person)
	}
	c.JSON(http.StatusOK, response)
}

// bindProject reads and checks the body of a create or edit request.
func bindProject(c *gin.Context) (services.ProjectInput, bool) {
	var request dto.ProjectRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return services.ProjectInput{}, false
	}
	input := services.ProjectInput{
		Name: request.Name, Description: request.Description,
		Status: domain.ProjectStatus(request.Status), Priority: domain.Priority(request.Priority),
		StartDate: request.StartDate, EndDate: request.EndDate,
	}
	if request.ManagerID != "" {
		managerID, _ := uuid.Parse(request.ManagerID) // the validator has checked the format
		input.ManagerID = &managerID
	}
	return input, true
}

func toPersonResponse(person *ent.User) dto.PersonResponse {
	return dto.PersonResponse{ID: person.ID, FullName: person.FullName, Role: person.Role, JobTitle: person.JobTitle}
}

func toProjectResponse(project *ent.Project, counts repositories.ProjectCounts) dto.ProjectResponse {
	response := dto.ProjectResponse{
		ID: project.ID, Name: project.Name, Description: project.Description,
		Status: project.Status, Priority: project.Priority,
		StartDate:   project.StartDate.Format("2006-01-02"),
		MemberCount: counts.Members, TaskCount: counts.Tasks, DoneCount: counts.Done,
		CreatedAt: project.CreatedAt,
	}
	if project.EndDate != nil {
		end := project.EndDate.Format("2006-01-02")
		response.EndDate = &end
	}
	if manager := project.Edges.Manager; manager != nil {
		response.Manager = toPersonResponse(manager)
	}
	return response
}

func toProjectDetailResponse(detail *services.ProjectDetail) dto.ProjectDetailResponse {
	members := make([]dto.PersonResponse, len(detail.Members))
	for i, member := range detail.Members {
		members[i] = toPersonResponse(member)
	}
	sort.Slice(members, func(a, b int) bool { return members[a].FullName < members[b].FullName })

	// The list and the detail count the same way: the people who joined. The manager
	// is part of the project anyway and is not counted.
	counts := detail.Counts
	counts.Members = len(members)
	return dto.ProjectDetailResponse{
		ProjectResponse: toProjectResponse(detail.Project, counts),
		Members:         members,
		Access: dto.ProjectAccessResponse{
			Edit: detail.Access.Edit, Delete: detail.Access.Delete, ManageMembers: detail.Access.ManageMembers,
		},
	}
}
