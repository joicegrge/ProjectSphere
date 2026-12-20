// Package domain holds the fixed values of the business, such as roles and
// statuses. The database schema, the services and the API all use these types,
// so each list of allowed values is written only once.
package domain

// Role decides what a user may do.
type Role string

const (
	RoleSuperAdmin     Role = "super_admin"     // runs the platform, belongs to no tenant
	RoleOrgAdmin       Role = "org_admin"       // runs one organization
	RoleProjectManager Role = "project_manager" // plans projects and assigns work
	RoleTeamMember     Role = "team_member"     // works on assigned tasks
)

// Values lists every allowed role. Ent calls it to build and validate the column.
func (Role) Values() []string {
	return toStrings(RoleSuperAdmin, RoleOrgAdmin, RoleProjectManager, RoleTeamMember)
}

// AccountStatus says whether a tenant or a user may use the platform.
type AccountStatus string

const (
	AccountActive   AccountStatus = "active"
	AccountInactive AccountStatus = "inactive"
)

// Values lists every allowed account status.
func (AccountStatus) Values() []string {
	return toStrings(AccountActive, AccountInactive)
}

// Priority is the urgency of a project or a task.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// Values lists every allowed priority.
func (Priority) Values() []string {
	return toStrings(PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent)
}

// ProjectStatus is the stage a project has reached.
type ProjectStatus string

const (
	ProjectPlanning  ProjectStatus = "planning"
	ProjectActive    ProjectStatus = "active"
	ProjectOnHold    ProjectStatus = "on_hold"
	ProjectCompleted ProjectStatus = "completed"
	ProjectCancelled ProjectStatus = "cancelled"
)

// Values lists every allowed project status.
func (ProjectStatus) Values() []string {
	return toStrings(ProjectPlanning, ProjectActive, ProjectOnHold, ProjectCompleted, ProjectCancelled)
}

// TaskStatus is the stage a task has reached.
type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in_progress"
	TaskInReview   TaskStatus = "in_review"
	TaskDone       TaskStatus = "done"
)

// Values lists every allowed task status.
func (TaskStatus) Values() []string {
	return toStrings(TaskTodo, TaskInProgress, TaskInReview, TaskDone)
}

// SupportAccessStatus is the stage of a Super Admin's request to view tenant data.
type SupportAccessStatus string

const (
	SupportPending  SupportAccessStatus = "pending"
	SupportApproved SupportAccessStatus = "approved"
	SupportRejected SupportAccessStatus = "rejected"
	SupportRevoked  SupportAccessStatus = "revoked"
)

// Values lists every allowed support access status.
func (SupportAccessStatus) Values() []string {
	return toStrings(SupportPending, SupportApproved, SupportRejected, SupportRevoked)
}

// toStrings converts typed constants to the plain strings Ent expects.
func toStrings[T ~string](values ...T) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}
	return out
}

// ProjectStatuses lists every project status, in the order of a project's life.
func ProjectStatuses() []ProjectStatus {
	return []ProjectStatus{ProjectPlanning, ProjectActive, ProjectOnHold, ProjectCompleted, ProjectCancelled}
}

// TaskStatuses lists every task status, in the order of the work.
func TaskStatuses() []TaskStatus {
	return []TaskStatus{TaskTodo, TaskInProgress, TaskInReview, TaskDone}
}
