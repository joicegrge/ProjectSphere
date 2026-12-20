package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// TaskHandler serves the tasks of the logged-in user's organization. The organization
// always comes from the login (CurrentTenantID), never from the request.
type TaskHandler struct{ tasks *services.TaskService }

// NewTaskHandler creates the handler.
func NewTaskHandler(tasks *services.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

// List returns one page of the tasks that the user may see.
//
//	@Summary		List tasks
//	@Description	A task is visible to everybody who can see its project. Use mine=true for "My Tasks".
//	@Tags			Tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			query	query		dto.TaskListQuery	false	"Search, filters, sorting and paging"
//	@Success		200		{object}	dto.TaskPage
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		422		{object}	dto.ErrorResponse
//	@Router			/tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	var query dto.TaskListQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	identity := middleware.CurrentIdentity(c)

	filter := repositories.TaskFilter{
		Paging:     paging(query.PageQuery),
		Search:     query.Search,
		Status:     domain.TaskStatus(query.Status),
		Priority:   domain.Priority(query.Priority),
		Overdue:    query.Overdue,
		SortBy:     query.Sort,
		Descending: query.Direction == "desc",
	}
	if id, ok := parseOptionalID(query.ProjectID); ok {
		filter.ProjectID = &id
	}
	if query.Mine {
		filter.AssigneeID = &identity.UserID
	} else if id, ok := parseOptionalID(query.AssigneeID); ok {
		filter.AssigneeID = &id
	}

	page, err := h.tasks.List(c.Request.Context(), identity, middleware.CurrentTenantID(c), filter)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, toTaskResponse))
}

// Get returns one task.
//
//	@Summary	Show a task
//	@Tags		Tasks
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Task ID"
//	@Success	200	{object}	dto.TaskResponse
//	@Failure	404	{object}	dto.ErrorResponse	"Not found, or not visible to this user"
//	@Router		/tasks/{id} [get]
func (h *TaskHandler) Get(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.tasks.Get(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(view))
}

// Create adds a task to a project.
//
//	@Summary	Create a task
//	@Tags		Tasks
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.CreateTaskRequest	true	"The task"
//	@Success	201		{object}	dto.TaskResponse
//	@Failure	403		{object}	dto.ErrorResponse	"No permission"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	var request dto.CreateTaskRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	projectID, _ := uuid.Parse(request.ProjectID) // the validator has checked the format
	input := taskInput(request.TaskFields)
	input.ProjectID = projectID

	view, err := h.tasks.Create(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), input)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toTaskResponse(view))
}

// Update changes a task.
//
//	@Summary	Edit a task
//	@Tags		Tasks
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string					true	"Task ID"
//	@Param		body	body		dto.UpdateTaskRequest	true	"The task"
//	@Success	200		{object}	dto.TaskResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	404		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.UpdateTaskRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.tasks.Update(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, taskInput(request.TaskFields))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(view))
}

// ChangeStatus changes only the status of a task.
//
//	@Summary		Change the status of a task
//	@Description	The person the task is assigned to may always do this. Everybody else needs the permission to edit tasks.
//	@Tags			Tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"Task ID"
//	@Param			body	body		dto.TaskStatusRequest	true	"The new status"
//	@Success		200		{object}	dto.TaskResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Router			/tasks/{id}/status [patch]
func (h *TaskHandler) ChangeStatus(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.TaskStatusRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.tasks.ChangeStatus(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, domain.TaskStatus(request.Status))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(view))
}

// Delete removes a task.
//
//	@Summary	Delete a task
//	@Tags		Tasks
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Task ID"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.tasks.Delete(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

// parseOptionalID reads an ID from a text that the validator has already checked.
func parseOptionalID(text string) (uuid.UUID, bool) {
	if text == "" {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(text)
	return id, err == nil
}

// taskInput turns the fields of a request into the input of the service.
func taskInput(fields dto.TaskFields) services.TaskInput {
	input := services.TaskInput{
		Title: fields.Title, Description: fields.Description,
		Status: domain.TaskStatus(fields.Status), Priority: domain.Priority(fields.Priority),
		DueDate: fields.DueDate,
	}
	if id, ok := parseOptionalID(fields.AssigneeID); ok {
		input.AssigneeID = &id
	}
	return input
}

func toTaskResponse(view services.TaskView) dto.TaskResponse {
	task := view.Task
	response := dto.TaskResponse{
		ID: task.ID, Title: task.Title, Description: task.Description,
		Status: task.Status, Priority: task.Priority, Overdue: view.Overdue,
		CompletedAt: task.CompletedAt, CreatedAt: task.CreatedAt,
		Access: dto.TaskAccessResponse{
			Edit: view.Access.Edit, Delete: view.Access.Delete, ChangeStatus: view.Access.ChangeStatus,
		},
	}
	if task.DueDate != nil {
		due := task.DueDate.Format("2006-01-02")
		response.DueDate = &due
	}
	if project := task.Edges.Project; project != nil {
		response.Project = dto.ProjectRefResponse{ID: project.ID, Name: project.Name}
	}
	if assignee := task.Edges.Assignee; assignee != nil {
		person := toPersonResponse(assignee)
		response.Assignee = &person
	}
	if creator := task.Edges.CreatedBy; creator != nil {
		response.CreatedBy = toPersonResponse(creator)
	}
	return response
}
