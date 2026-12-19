package dto

import (
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/internal/domain"
)

// ProjectListQuery filters and sorts the project list.
type ProjectListQuery struct {
	PageQuery
	Search    string `form:"search" binding:"max=100"`
	Status    string `form:"status" binding:"omitempty,oneof=planning active on_hold completed cancelled"`
	Priority  string `form:"priority" binding:"omitempty,oneof=low medium high urgent"`
	Sort      string `form:"sort,default=createdAt" binding:"oneof=name status priority startDate endDate createdAt"`
	Direction string `form:"direction,default=desc" binding:"oneof=asc desc"`
}

// ProjectRequest creates or changes a project. There is no organization in it: the
// project always belongs to the organization of the user who sends the request.
type ProjectRequest struct {
	Name        string `json:"name" binding:"required,notblank,max=150"`
	Description string `json:"description" binding:"max=5000"`
	Status      string `json:"status" binding:"required,oneof=planning active on_hold completed cancelled"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high urgent"`
	StartDate   string `json:"startDate" binding:"required,datetime=2006-01-02" example:"2026-12-31"`
	EndDate     string `json:"endDate" binding:"omitempty,datetime=2006-01-02" example:"2027-03-31"`
	// ManagerID is optional. Without it, the user who sends the request manages the
	// project. Only the Organization Admin may name somebody else.
	ManagerID string `json:"managerId" binding:"omitempty,uuid"`
}

// PersonResponse is a person of the organization, as much as a picker needs.
type PersonResponse struct {
	ID       uuid.UUID   `json:"id"`
	FullName string      `json:"fullName"`
	Role     domain.Role `json:"role"`
	JobTitle string      `json:"jobTitle"`
}

// ProjectResponse is a project in a list.
type ProjectResponse struct {
	ID          uuid.UUID            `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Status      domain.ProjectStatus `json:"status"`
	Priority    domain.Priority      `json:"priority"`
	StartDate   string               `json:"startDate" example:"2026-12-31"`
	EndDate     *string              `json:"endDate"`
	Manager     PersonResponse       `json:"manager"`
	MemberCount int                  `json:"memberCount"`
	TaskCount   int                  `json:"taskCount"`
	DoneCount   int                  `json:"doneCount"`
	CreatedAt   time.Time            `json:"createdAt"`
}

// ProjectAccessResponse says which actions the user may do with this project.
type ProjectAccessResponse struct {
	Edit          bool `json:"edit"`
	Delete        bool `json:"delete"`
	ManageMembers bool `json:"manageMembers"`
}

// ProjectDetailResponse is one project with its members.
type ProjectDetailResponse struct {
	ProjectResponse
	Members []PersonResponse      `json:"members"`
	Access  ProjectAccessResponse `json:"access"`
}

// AddMemberRequest adds a person to a project.
type AddMemberRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

// DirectoryQuery searches the people of the organization.
type DirectoryQuery struct {
	Search string `form:"search" binding:"max=100"`
	Role   string `form:"role" binding:"omitempty,oneof=org_admin project_manager team_member"`
}

// ProjectPage names a page of projects, because the API documentation cannot describe
// PageResponse[T] directly.
type ProjectPage = PageResponse[ProjectResponse]
