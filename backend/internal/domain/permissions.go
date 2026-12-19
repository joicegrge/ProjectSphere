package domain

// Permission is one action that an Organization Admin can allow or forbid for
// the Project Manager and Team Member roles of their organization.
type Permission string

const (
	PermProjectCreate  Permission = "project.create"
	PermProjectUpdate  Permission = "project.update"
	PermProjectDelete  Permission = "project.delete"
	PermProjectMembers Permission = "project.manage_members"
	PermTaskCreate     Permission = "task.create"
	PermTaskUpdate     Permission = "task.update" // all fields; assignees can always change the status
	PermTaskDelete     Permission = "task.delete"
	PermCommentCreate  Permission = "comment.create"
	PermFileUpload     Permission = "file.upload"
	PermAuditView      Permission = "audit.view"
)

// Values lists every allowed permission.
func (Permission) Values() []string {
	return toStrings(
		PermProjectCreate, PermProjectUpdate, PermProjectDelete, PermProjectMembers,
		PermTaskCreate, PermTaskUpdate, PermTaskDelete,
		PermCommentCreate, PermFileUpload, PermAuditView,
	)
}

// DefaultPermissions returns what each configurable role may do in a new
// organization. The Organization Admin is not listed because that role always
// has every permission, so admins cannot lock themselves out.
func DefaultPermissions() map[Role][]Permission {
	return map[Role][]Permission{
		RoleProjectManager: {
			PermProjectCreate, PermProjectUpdate, PermProjectMembers,
			PermTaskCreate, PermTaskUpdate, PermTaskDelete,
			PermCommentCreate, PermFileUpload,
		},
		RoleTeamMember: {PermCommentCreate, PermFileUpload},
	}
}
