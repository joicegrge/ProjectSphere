package dto

import (
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// TaskListQuery filters and sorts the task list.
type TaskListQuery struct {
	PageQuery
	Search     string `form:"search" binding:"max=100"`
	Status     string `form:"status" binding:"omitempty,oneof=todo in_progress in_review done"`
	Priority   string `form:"priority" binding:"omitempty,oneof=low medium high urgent"`
	ProjectID  string `form:"projectId" binding:"omitempty,uuid"`
	AssigneeID string `form:"assigneeId" binding:"omitempty,uuid"`
	// Mine keeps the tasks that are assigned to the user who asks ("My Tasks"). It
	// replaces AssigneeID, so nobody can ask for "my" tasks of somebody else.
	Mine      bool   `form:"mine"`
	Overdue   bool   `form:"overdue"`
	Sort      string `form:"sort,default=createdAt" binding:"oneof=title status priority dueDate createdAt"`
	Direction string `form:"direction,default=desc" binding:"oneof=asc desc"`
}

// CreateTaskRequest adds a task to a project.
type CreateTaskRequest struct {
	ProjectID string `json:"projectId" binding:"required,uuid"`
	TaskFields
}

// UpdateTaskRequest changes a task. It has no project, because a task never moves.
type UpdateTaskRequest struct {
	TaskFields
}

// TaskFields are the fields that a user may set on a task. There is no organization in
// them: the task always belongs to the organization of the project.
type TaskFields struct {
	Title       string `json:"title" binding:"required,notblank,max=200"`
	Description string `json:"description" binding:"max=5000"`
	Status      string `json:"status" binding:"required,oneof=todo in_progress in_review done"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high urgent"`
	DueDate     string `json:"dueDate" binding:"omitempty,datetime=2006-01-02" example:"2026-12-31"`
	// AssigneeID is the manager or a member of the project. Empty means nobody.
	AssigneeID string `json:"assigneeId" binding:"omitempty,uuid"`
}

// TaskStatusRequest changes only the status of a task.
type TaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=todo in_progress in_review done"`
}

// ProjectRefResponse names the project of a task.
type ProjectRefResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// TaskAccessResponse says which actions the user may do with this task.
type TaskAccessResponse struct {
	Edit         bool `json:"edit"`
	Delete       bool `json:"delete"`
	ChangeStatus bool `json:"changeStatus"`
}

// TaskResponse is a task, in a list and on its own page.
type TaskResponse struct {
	ID          uuid.UUID         `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      domain.TaskStatus `json:"status"`
	Priority    domain.Priority   `json:"priority"`
	DueDate     *string           `json:"dueDate" example:"2026-12-31"`
	// Overdue is true when the due date has passed and the task is not done.
	Overdue     bool               `json:"overdue"`
	Project     ProjectRefResponse `json:"project"`
	Assignee    *PersonResponse    `json:"assignee"`
	CreatedBy   PersonResponse     `json:"createdBy"`
	CompletedAt *time.Time         `json:"completedAt"`
	CreatedAt   time.Time          `json:"createdAt"`
	Access      TaskAccessResponse `json:"access"`
}

// TaskPage names a page of tasks, because the API documentation cannot describe
// PageResponse[T] directly.
type TaskPage = PageResponse[TaskResponse]
