package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// dateLayout is how dates travel in the API, for example 2026-12-31.
const dateLayout = "2006-01-02"

// ProjectService holds the rules for projects.
//
// Two kinds of rules apply, and both are checked here on every request:
//  1. Visibility: the Organization Admin sees every project of the organization,
//     everybody else only the projects they manage or belong to. A project that is
//     not visible answers "not found", as if it did not exist.
//  2. Permission: to change a project, a user must be the Organization Admin or the
//     manager of that project, and must have the permission for the action.
type ProjectService struct {
	store *repositories.Store
	authz *Authorizer
	files FileStore
}

// NewProjectService creates the service.
func NewProjectService(store *repositories.Store, authz *Authorizer, files FileStore) *ProjectService {
	return &ProjectService{store: store, authz: authz, files: files}
}

// ProjectInput holds the fields of a project as the client sends them.
type ProjectInput struct {
	Name        string
	Description string
	Status      domain.ProjectStatus
	Priority    domain.Priority
	StartDate   string
	EndDate     string     // empty means no end date
	ManagerID   *uuid.UUID // empty means the user who sends the request
}

// ProjectSummary is a project in a list.
type ProjectSummary struct {
	Project *ent.Project
	Counts  repositories.ProjectCounts
}

// ProjectAccess tells the client which buttons to offer. The server checks the same
// rules again when the action is sent, so this is only for convenience.
type ProjectAccess struct{ Edit, Delete, ManageMembers bool }

// ProjectDetail is one project with its members.
type ProjectDetail struct {
	Project *ent.Project
	Members []*ent.User
	Counts  repositories.ProjectCounts
	Access  ProjectAccess
}

// List returns one page of the projects that the user may see.
func (s *ProjectService) List(ctx context.Context, identity domain.Identity, tenantID uuid.UUID, filter repositories.ProjectFilter) (Page[ProjectSummary], error) {
	filter.Scope = scopeOf(identity, tenantID)
	filter.Search = strings.TrimSpace(filter.Search)

	projects, total, err := s.store.Projects.List(ctx, filter)
	if err != nil {
		return Page[ProjectSummary]{}, fmt.Errorf("list projects: %w", err)
	}

	ids := make([]uuid.UUID, len(projects))
	for i, project := range projects {
		ids[i] = project.ID
	}
	counts, err := s.store.Projects.Counts(ctx, tenantID, ids)
	if err != nil {
		return Page[ProjectSummary]{}, fmt.Errorf("count project content: %w", err)
	}

	items := make([]ProjectSummary, len(projects))
	for i, project := range projects {
		items[i] = ProjectSummary{Project: project, Counts: counts[project.ID]}
	}
	return Page[ProjectSummary]{Items: items, Total: total}, nil
}

// Get returns one project, if the user may see it.
func (s *ProjectService) Get(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (*ProjectDetail, error) {
	project, err := s.find(ctx, identity, tenantID, id)
	if err != nil {
		return nil, err
	}

	counts, err := s.store.Projects.Counts(ctx, tenantID, []uuid.UUID{id})
	if err != nil {
		return nil, fmt.Errorf("count project content: %w", err)
	}

	detail := &ProjectDetail{Project: project, Counts: counts[id]}
	for _, member := range project.Edges.Members {
		detail.Members = append(detail.Members, member.Edges.User)
	}

	// The three flags use the same rule as the actions themselves.
	if canManage(identity, project) {
		for permission, flag := range map[domain.Permission]*bool{
			domain.PermProjectUpdate:  &detail.Access.Edit,
			domain.PermProjectDelete:  &detail.Access.Delete,
			domain.PermProjectMembers: &detail.Access.ManageMembers,
		} {
			if *flag, err = s.authz.Has(ctx, identity, permission); err != nil {
				return nil, err
			}
		}
	}
	return detail, nil
}

// Create adds a project. A Project Manager can only create projects that they manage
// themselves. The Organization Admin can choose any manager.
func (s *ProjectService) Create(ctx context.Context, actor Actor, tenantID uuid.UUID, input ProjectInput) (*ProjectDetail, error) {
	if err := s.authz.Require(ctx, actor.Identity, domain.PermProjectCreate); err != nil {
		return nil, err
	}

	managerID := actor.UserID
	if input.ManagerID != nil {
		managerID = *input.ManagerID
	}
	if managerID != actor.UserID && actor.Role != domain.RoleOrgAdmin {
		return nil, apperror.Forbidden("Only an administrator can choose another manager.")
	}
	data, err := s.validate(ctx, tenantID, input, managerID)
	if err != nil {
		return nil, err
	}

	var created *ent.Project
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		if created, err = tx.Projects.Create(ctx, tenantID, data); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, projectEntry(actor, tenantID, created.ID, "project.created", nil))
	})
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	return s.Get(ctx, actor.Identity, tenantID, created.ID)
}

// Update changes a project. Only the Organization Admin can give it another manager.
func (s *ProjectService) Update(ctx context.Context, actor Actor, tenantID, id uuid.UUID, input ProjectInput) (*ProjectDetail, error) {
	existing, err := s.authorize(ctx, actor, tenantID, id, domain.PermProjectUpdate)
	if err != nil {
		return nil, err
	}

	managerID := existing.ManagerID
	if input.ManagerID != nil {
		managerID = *input.ManagerID
	}
	managerChanged := managerID != existing.ManagerID
	if managerChanged && actor.Role != domain.RoleOrgAdmin {
		return nil, apperror.Forbidden("Only an administrator can choose another manager.")
	}
	data, err := s.validate(ctx, tenantID, input, managerID)
	if err != nil {
		return nil, err
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Projects.Update(ctx, tenantID, id, data); err != nil {
			return err
		}
		// A manager is part of the project anyway, so a second entry as a member
		// would only be confusing.
		if managerChanged {
			if _, err := tx.Projects.RemoveMember(ctx, tenantID, id, managerID); err != nil {
				return err
			}
			// The old manager is no longer part of the project, so their tasks are free.
			if err := tx.Tasks.UnassignInProject(ctx, tenantID, id, existing.ManagerID); err != nil {
				return err
			}
		}

		details := map[string]any{}
		if existing.Status != data.Status {
			details["status"] = map[string]string{"from": string(existing.Status), "to": string(data.Status)}
		}
		if managerChanged {
			details["manager"] = "changed"
		}
		return tx.Audit.Record(ctx, projectEntry(actor, tenantID, id, "project.updated", details))
	})
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	return s.Get(ctx, actor.Identity, tenantID, id)
}

// Delete removes a project with its tasks.
func (s *ProjectService) Delete(ctx context.Context, actor Actor, tenantID, id uuid.UUID) error {
	existing, err := s.authorize(ctx, actor, tenantID, id, domain.PermProjectDelete)
	if err != nil {
		return err
	}
	// The files of all its tasks are found first, and removed after the project is gone.
	files, err := s.store.Attachments.FilesOfProject(ctx, tenantID, id)
	if err != nil {
		return fmt.Errorf("list files of the project: %w", err)
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Projects.Delete(ctx, tenantID, id); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, projectEntry(actor, tenantID, id, "project.deleted",
			map[string]any{"name": existing.Name}))
	})
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	removeFiles(s.files, tenantID, files)
	return nil
}

// AddMember adds a person to the project.
func (s *ProjectService) AddMember(ctx context.Context, actor Actor, tenantID, projectID, userID uuid.UUID) error {
	project, err := s.authorize(ctx, actor, tenantID, projectID, domain.PermProjectMembers)
	if err != nil {
		return err
	}

	// Another organization's user answers the same as a user that does not exist.
	person, err := s.store.Users.FindInTenant(ctx, tenantID, userID)
	if ent.IsNotFound(err) {
		return apperror.NotFound("This user does not exist.")
	}
	if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	if person.Status != domain.AccountActive {
		return apperror.Validation(map[string]string{"userId": "Inactive users cannot join a project."})
	}
	if userID == project.ManagerID {
		return apperror.Conflict("The manager is already part of this project.", nil)
	}
	if already, err := s.store.Projects.IsMember(ctx, tenantID, projectID, userID); err != nil {
		return fmt.Errorf("check membership: %w", err)
	} else if already {
		return apperror.Conflict("This person is already a member.", nil)
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Projects.AddMember(ctx, tenantID, projectID, userID); err != nil {
			return err
		}
		if err := tx.Audit.Record(ctx, projectEntry(actor, tenantID, projectID, "project.member_added",
			map[string]any{"userId": userID.String()})); err != nil {
			return err
		}
		return notify(ctx, tx, tenantID, actor.UserID, Alert{
			Type: "project.member_added", Title: "You were added to a project", Message: project.Name,
			EntityType: "project", EntityID: projectID,
		}, &userID)
	})
	if ent.IsConstraintError(err) { // two requests at the same moment
		return apperror.Conflict("This person is already a member.", nil)
	}
	if err != nil {
		return fmt.Errorf("add member: %w", err)
	}
	return nil
}

// RemoveMember takes a person out of the project.
func (s *ProjectService) RemoveMember(ctx context.Context, actor Actor, tenantID, projectID, userID uuid.UUID) error {
	if _, err := s.authorize(ctx, actor, tenantID, projectID, domain.PermProjectMembers); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(tx *repositories.Store) error {
		removed, err := tx.Projects.RemoveMember(ctx, tenantID, projectID, userID)
		if err != nil {
			return fmt.Errorf("remove member: %w", err)
		}
		if !removed {
			return apperror.NotFound("This person is not a member of the project.")
		}
		// Somebody who left cannot keep tasks of the project.
		if err := tx.Tasks.UnassignInProject(ctx, tenantID, projectID, userID); err != nil {
			return fmt.Errorf("unassign tasks: %w", err)
		}
		return tx.Audit.Record(ctx, projectEntry(actor, tenantID, projectID, "project.member_removed",
			map[string]any{"userId": userID.String()}))
	})
}

// authorize loads the project and checks the rules for changing it, in this order:
// visible (else 404), managed by the user or user is an admin (else 403), and the user
// has the permission (else 403).
func (s *ProjectService) authorize(ctx context.Context, actor Actor, tenantID, id uuid.UUID, permission domain.Permission) (*ent.Project, error) {
	project, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !canManage(actor.Identity, project) {
		return nil, apperror.Forbidden("Only the manager of this project can do this.")
	}
	if err := s.authz.Require(ctx, actor.Identity, permission); err != nil {
		return nil, err
	}
	return project, nil
}

// find loads a project that the user may see.
func (s *ProjectService) find(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (*ent.Project, error) {
	project, err := s.store.Projects.Find(ctx, scopeOf(identity, tenantID), id)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This project does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load project: %w", err)
	}
	return project, nil
}

// validate checks the input and turns it into the data that is saved.
func (s *ProjectService) validate(ctx context.Context, tenantID uuid.UUID, input ProjectInput, managerID uuid.UUID) (repositories.ProjectData, error) {
	problems := map[string]string{}

	start, err := time.Parse(dateLayout, input.StartDate)
	if err != nil {
		problems["startDate"] = "Enter a valid date."
	}
	var end *time.Time
	if input.EndDate != "" {
		parsed, err := time.Parse(dateLayout, input.EndDate)
		switch {
		case err != nil:
			problems["endDate"] = "Enter a valid date."
		case problems["startDate"] == "" && parsed.Before(start):
			problems["endDate"] = "The end date cannot be before the start date."
		default:
			end = &parsed
		}
	}

	// The same answer for a user who does not exist and for one of another organization.
	manager, err := s.store.Users.FindInTenant(ctx, tenantID, managerID)
	switch {
	case ent.IsNotFound(err):
		problems["managerId"] = "Choose an active Project Manager or Organization Admin."
	case err != nil:
		return repositories.ProjectData{}, fmt.Errorf("load manager: %w", err)
	case manager.Status != domain.AccountActive ||
		(manager.Role != domain.RoleProjectManager && manager.Role != domain.RoleOrgAdmin):
		problems["managerId"] = "Choose an active Project Manager or Organization Admin."
	}
	if len(problems) > 0 {
		return repositories.ProjectData{}, apperror.Validation(problems)
	}

	return repositories.ProjectData{
		Name: strings.TrimSpace(input.Name), Description: strings.TrimSpace(input.Description),
		Status: input.Status, Priority: input.Priority,
		StartDate: start, EndDate: end, ManagerID: managerID,
	}, nil
}

// scopeOf says which projects the user may see.
func scopeOf(identity domain.Identity, tenantID uuid.UUID) repositories.ProjectScope {
	return repositories.ProjectScope{
		TenantID: tenantID, UserID: identity.UserID, All: identity.Role == domain.RoleOrgAdmin,
	}
}

// canManage reports whether the user runs the project: the Organization Admin, or the
// manager of this project.
func canManage(identity domain.Identity, project *ent.Project) bool {
	return identity.Role == domain.RoleOrgAdmin || project.ManagerID == identity.UserID
}

// projectEntry prepares the history entry for an action on a project.
func projectEntry(actor Actor, tenantID, projectID uuid.UUID, action string, details map[string]any) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "project", EntityID: &projectID, Details: details, IPAddress: actor.IPAddress,
	}
}
