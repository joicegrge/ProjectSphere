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

// TaskService holds the rules for tasks.
//
//   - A task can be seen by everybody who can see its project (see ProjectService).
//     Any other task answers "not found".
//   - Creating, editing and deleting need the permissions task.create, task.update and
//     task.delete.
//   - The person a task is assigned to may always change its status, without any
//     permission, because that is their work.
//   - A task can only be assigned to the manager or a member of its project.
type TaskService struct {
	store *repositories.Store
	authz *Authorizer
	files FileStore
}

// NewTaskService creates the service.
func NewTaskService(store *repositories.Store, authz *Authorizer, files FileStore) *TaskService {
	return &TaskService{store: store, authz: authz, files: files}
}

// TaskInput holds the fields of a task as the client sends them.
type TaskInput struct {
	ProjectID   uuid.UUID // only used when creating: a task never changes its project
	Title       string
	Description string
	Status      domain.TaskStatus
	Priority    domain.Priority
	DueDate     string     // empty means no due date
	AssigneeID  *uuid.UUID // empty means nobody
}

// TaskAccess tells the client which actions the user may do with a task.
type TaskAccess struct{ Edit, Delete, ChangeStatus bool }

// TaskView is a task together with what the user needs to know about it.
type TaskView struct {
	Task    *ent.Task
	Overdue bool
	Access  TaskAccess
}

// List returns one page of the tasks that the user may see.
func (s *TaskService) List(ctx context.Context, identity domain.Identity, tenantID uuid.UUID, filter repositories.TaskFilter) (Page[TaskView], error) {
	filter.Scope = scopeOf(identity, tenantID)
	filter.Search = strings.TrimSpace(filter.Search)
	filter.Today = today()

	rights, err := s.rights(ctx, identity)
	if err != nil {
		return Page[TaskView]{}, err
	}
	tasks, total, err := s.store.Tasks.List(ctx, filter)
	if err != nil {
		return Page[TaskView]{}, fmt.Errorf("list tasks: %w", err)
	}

	items := make([]TaskView, len(tasks))
	for i, found := range tasks {
		items[i] = s.view(found, identity, rights)
	}
	return Page[TaskView]{Items: items, Total: total}, nil
}

// Get returns one task, if the user may see it.
func (s *TaskService) Get(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (TaskView, error) {
	found, err := s.find(ctx, identity, tenantID, id)
	if err != nil {
		return TaskView{}, err
	}
	rights, err := s.rights(ctx, identity)
	if err != nil {
		return TaskView{}, err
	}
	return s.view(found, identity, rights), nil
}

// Create adds a task to a project that the user can see.
func (s *TaskService) Create(ctx context.Context, actor Actor, tenantID uuid.UUID, input TaskInput) (TaskView, error) {
	if err := s.authz.Require(ctx, actor.Identity, domain.PermTaskCreate); err != nil {
		return TaskView{}, err
	}

	// A project that does not exist, one of another organization and one that the
	// user cannot see all give the same answer.
	project, err := s.store.Projects.Find(ctx, scopeOf(actor.Identity, tenantID), input.ProjectID)
	if ent.IsNotFound(err) {
		return TaskView{}, apperror.Validation(map[string]string{"projectId": "Choose one of your projects."})
	}
	if err != nil {
		return TaskView{}, fmt.Errorf("load project: %w", err)
	}

	data, err := s.validate(ctx, tenantID, project, input, nil)
	if err != nil {
		return TaskView{}, err
	}

	var created *ent.Task
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		if created, err = tx.Tasks.Create(ctx, tenantID, project.ID, actor.UserID, data); err != nil {
			return err
		}
		if err := tx.Audit.Record(ctx, taskEntry(actor, tenantID, created.ID, "task.created",
			map[string]any{"project": project.Name})); err != nil {
			return err
		}
		return notify(ctx, tx, tenantID, actor.UserID, taskAssigned(created.ID, data.Title), data.AssigneeID)
	})
	if err != nil {
		return TaskView{}, fmt.Errorf("create task: %w", err)
	}
	return s.Get(ctx, actor.Identity, tenantID, created.ID)
}

// Update changes all editable fields of a task.
func (s *TaskService) Update(ctx context.Context, actor Actor, tenantID, id uuid.UUID, input TaskInput) (TaskView, error) {
	existing, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return TaskView{}, err
	}
	if err := s.authz.Require(ctx, actor.Identity, domain.PermTaskUpdate); err != nil {
		return TaskView{}, err
	}

	project, err := s.store.Projects.Find(ctx, scopeOf(actor.Identity, tenantID), existing.ProjectID)
	if err != nil {
		return TaskView{}, fmt.Errorf("load project: %w", err)
	}
	data, err := s.validate(ctx, tenantID, project, input, existing)
	if err != nil {
		return TaskView{}, err
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Tasks.Update(ctx, tenantID, id, data); err != nil {
			return err
		}
		if err := tx.Audit.Record(ctx, taskEntry(actor, tenantID, id, "task.updated", changes(existing, data))); err != nil {
			return err
		}
		// Only a new assignee is told. Somebody who already had the task is not.
		if sameUser(existing.AssigneeID, data.AssigneeID) {
			return nil
		}
		return notify(ctx, tx, tenantID, actor.UserID, taskAssigned(id, data.Title), data.AssigneeID)
	})
	if err != nil {
		return TaskView{}, fmt.Errorf("update task: %w", err)
	}
	return s.Get(ctx, actor.Identity, tenantID, id)
}

// ChangeStatus changes only the status. The person the task is assigned to may always
// do it. Everybody else needs the permission to edit tasks.
func (s *TaskService) ChangeStatus(ctx context.Context, actor Actor, tenantID, id uuid.UUID, status domain.TaskStatus) (TaskView, error) {
	existing, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return TaskView{}, err
	}
	if existing.AssigneeID == nil || *existing.AssigneeID != actor.UserID {
		if err := s.authz.Require(ctx, actor.Identity, domain.PermTaskUpdate); err != nil {
			return TaskView{}, err
		}
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Tasks.SetStatus(ctx, tenantID, id, status, completionTime(existing, status)); err != nil {
			return err
		}
		if existing.Status == status {
			return nil // nothing changed, so there is nothing to record
		}
		if err := tx.Audit.Record(ctx, taskEntry(actor, tenantID, id, "task.status_changed",
			map[string]any{"status": map[string]string{"from": string(existing.Status), "to": string(status)}})); err != nil {
			return err
		}
		// The person who created the task, and its assignee, want to know how it goes.
		return notify(ctx, tx, tenantID, actor.UserID, Alert{
			Type: "task.status_changed", Title: "Task status changed",
			Message:    fmt.Sprintf("“%s” is now %s.", existing.Title, strings.ReplaceAll(string(status), "_", " ")),
			EntityType: "task", EntityID: id,
		}, &existing.CreatedByID, existing.AssigneeID)
	})
	if err != nil {
		return TaskView{}, fmt.Errorf("change task status: %w", err)
	}
	return s.Get(ctx, actor.Identity, tenantID, id)
}

// Delete removes a task with its comments and files.
func (s *TaskService) Delete(ctx context.Context, actor Actor, tenantID, id uuid.UUID) error {
	existing, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return err
	}
	if err := s.authz.Require(ctx, actor.Identity, domain.PermTaskDelete); err != nil {
		return err
	}
	// The database removes the file records with the task. The files on disk are found
	// first, and removed after the task is gone.
	files, err := s.store.Attachments.FilesOfTask(ctx, tenantID, id)
	if err != nil {
		return fmt.Errorf("list files of the task: %w", err)
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Tasks.Delete(ctx, tenantID, id); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, taskEntry(actor, tenantID, id, "task.deleted",
			map[string]any{"title": existing.Title}))
	})
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	removeFiles(s.files, tenantID, files)
	return nil
}

// find loads a task that the user may see.
func (s *TaskService) find(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (*ent.Task, error) {
	found, err := s.store.Tasks.Find(ctx, scopeOf(identity, tenantID), id)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This task does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load task: %w", err)
	}
	return found, nil
}

// validate checks the input and turns it into the data that is saved. existing is the
// task before the change, or nil when a task is being created.
func (s *TaskService) validate(ctx context.Context, tenantID uuid.UUID, project *ent.Project, input TaskInput, existing *ent.Task) (repositories.TaskData, error) {
	problems := map[string]string{}

	var due *time.Time
	if input.DueDate != "" {
		parsed, err := time.Parse(dateLayout, input.DueDate)
		if err != nil {
			problems["dueDate"] = "Enter a valid date."
		} else {
			due = &parsed
		}
	}

	// The assignee must take part in the project: its manager, or one of its members.
	if input.AssigneeID != nil {
		if problem, err := s.assigneeProblem(ctx, tenantID, project, *input.AssigneeID); err != nil {
			return repositories.TaskData{}, err
		} else if problem != "" {
			problems["assigneeId"] = problem
		}
	}
	if len(problems) > 0 {
		return repositories.TaskData{}, apperror.Validation(problems)
	}

	return repositories.TaskData{
		Title: strings.TrimSpace(input.Title), Description: strings.TrimSpace(input.Description),
		Status: input.Status, Priority: input.Priority, DueDate: due, AssigneeID: input.AssigneeID,
		CompletedAt: completionTime(existing, input.Status),
	}, nil
}

// assigneeProblem explains why somebody cannot get a task, or returns an empty text.
// The same text is used for every reason, so that it reveals nothing about other users.
func (s *TaskService) assigneeProblem(ctx context.Context, tenantID uuid.UUID, project *ent.Project, userID uuid.UUID) (string, error) {
	const message = "Choose the manager or a member of this project."

	person, err := s.store.Users.FindInTenant(ctx, tenantID, userID)
	if ent.IsNotFound(err) {
		return message, nil
	}
	if err != nil {
		return "", fmt.Errorf("load assignee: %w", err)
	}
	if person.Status != domain.AccountActive {
		return message, nil
	}
	if userID == project.ManagerID {
		return "", nil
	}
	member, err := s.store.Projects.IsMember(ctx, tenantID, project.ID, userID)
	if err != nil {
		return "", fmt.Errorf("check membership: %w", err)
	}
	if !member {
		return message, nil
	}
	return "", nil
}

// taskRights are the two permissions that decide the buttons of every task. They are
// looked up once per request, and not once per task.
type taskRights struct{ update, delete bool }

func (s *TaskService) rights(ctx context.Context, identity domain.Identity) (taskRights, error) {
	update, err := s.authz.Has(ctx, identity, domain.PermTaskUpdate)
	if err != nil {
		return taskRights{}, err
	}
	del, err := s.authz.Has(ctx, identity, domain.PermTaskDelete)
	if err != nil {
		return taskRights{}, err
	}
	return taskRights{update: update, delete: del}, nil
}

func (s *TaskService) view(found *ent.Task, identity domain.Identity, rights taskRights) TaskView {
	assigned := found.AssigneeID != nil && *found.AssigneeID == identity.UserID
	return TaskView{
		Task:    found,
		Overdue: isOverdue(found, today()),
		Access: TaskAccess{
			Edit: rights.update, Delete: rights.delete,
			ChangeStatus: rights.update || assigned,
		},
	}
}

// today is the current date, in UTC, without the time of day.
func today() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// isOverdue is true for a task that is not done and whose due date has passed.
func isOverdue(found *ent.Task, now time.Time) bool {
	return found.DueDate != nil && found.DueDate.Before(now) && found.Status != domain.TaskDone
}

// completionTime gives the completion time that belongs to a status. A task that is
// already done keeps its time. A task that becomes done gets the current time. Any
// other status has none. The database rejects every other combination.
func completionTime(existing *ent.Task, status domain.TaskStatus) *time.Time {
	if status != domain.TaskDone {
		return nil
	}
	if existing != nil && existing.CompletedAt != nil {
		return existing.CompletedAt
	}
	now := time.Now()
	return &now
}

// changes lists what an edit changed, for the history.
func changes(before *ent.Task, after repositories.TaskData) map[string]any {
	details := map[string]any{}
	if before.Status != after.Status {
		details["status"] = map[string]string{"from": string(before.Status), "to": string(after.Status)}
	}
	if (before.AssigneeID == nil) != (after.AssigneeID == nil) ||
		(before.AssigneeID != nil && after.AssigneeID != nil && *before.AssigneeID != *after.AssigneeID) {
		details["assignee"] = "changed"
	}
	return details
}

// taskEntry prepares the history entry for an action on a task.
func taskEntry(actor Actor, tenantID, taskID uuid.UUID, action string, details map[string]any) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "task", EntityID: &taskID, Details: details, IPAddress: actor.IPAddress,
	}
}

// taskAssigned is the alert for a person who got a task.
func taskAssigned(id uuid.UUID, title string) Alert {
	return Alert{Type: "task.assigned", Title: "A task was assigned to you", Message: title, EntityType: "task", EntityID: id}
}

// sameUser compares two optional people.
func sameUser(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
