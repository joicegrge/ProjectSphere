package repositories

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/domain"
)

// TaskRepository reads and writes tasks.
//
// A task can be seen when its project can be seen. Every read therefore takes the
// ProjectScope of the user, so a task of an invisible project is never loaded.
// Every method also filters by the tenant ID, including updates and deletes.
type TaskRepository struct{ client *ent.Client }

// TaskFilter describes a page of the task list.
type TaskFilter struct {
	Paging
	Scope      ProjectScope
	Search     string // part of the title or description
	Status     domain.TaskStatus
	Priority   domain.Priority
	ProjectID  *uuid.UUID
	AssigneeID *uuid.UUID
	// Overdue keeps tasks whose due date is before Today and that are not done.
	Overdue    bool
	Today      time.Time
	SortBy     string // title, status, priority, dueDate or createdAt
	Descending bool
}

// TaskData holds the fields of a task that a user may set.
type TaskData struct {
	Title       string
	Description string
	Status      domain.TaskStatus
	Priority    domain.Priority
	DueDate     *time.Time
	AssigneeID  *uuid.UUID
	// CompletedAt is set exactly when the status is done. The database enforces it.
	CompletedAt *time.Time
}

var taskSortColumns = map[string]string{
	"title":     task.FieldTitle,
	"createdAt": task.FieldCreatedAt,
}

// taskStatusOrder sorts by the stage of the work, not alphabetically.
var taskStatusOrder = []string{
	string(domain.TaskTodo), string(domain.TaskInProgress),
	string(domain.TaskInReview), string(domain.TaskDone),
}

// List returns one page of the tasks that the scope allows, and the total number of
// matches.
func (r *TaskRepository) List(ctx context.Context, f TaskFilter) ([]*ent.Task, int, error) {
	query := r.client.Task.Query().Where(
		task.TenantID(f.Scope.TenantID),
		task.HasProjectWith(f.Scope.predicate()),
	)
	if f.Search != "" {
		query.Where(task.Or(task.TitleContainsFold(f.Search), task.DescriptionContainsFold(f.Search)))
	}
	if f.Status != "" {
		query.Where(task.StatusEQ(f.Status))
	}
	if f.Priority != "" {
		query.Where(task.PriorityEQ(f.Priority))
	}
	if f.ProjectID != nil {
		query.Where(task.ProjectID(*f.ProjectID))
	}
	if f.AssigneeID != nil {
		query.Where(task.AssigneeID(*f.AssigneeID))
	}
	if f.Overdue {
		query.Where(task.DueDateLT(f.Today), task.StatusNEQ(domain.TaskDone))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var order func(*sql.Selector)
	switch f.SortBy {
	case "priority":
		order = rankOrder(task.FieldPriority, priorityOrder, f.Descending)
	case "status":
		order = rankOrder(task.FieldStatus, taskStatusOrder, f.Descending)
	case "dueDate":
		order = nullsLastOrder(task.FieldDueDate, f.Descending)
	default:
		order = orderBy(taskSortColumns, f.SortBy, task.FieldCreatedAt, f.Descending)
	}
	tasks, err := query.
		Order(order, task.ByID()).
		Offset(f.offset()).Limit(f.PageSize).
		WithProject().WithAssignee().WithCreatedBy().
		All(ctx)
	return tasks, total, err
}

// nullsLastOrder sorts by a column that may be empty, and always puts the rows with
// no value at the end. Without it, a descending sort would start with them.
func nullsLastOrder(column string, descending bool) func(*sql.Selector) {
	return func(s *sql.Selector) {
		direction := "ASC"
		if descending {
			direction = "DESC"
		}
		s.OrderExpr(sql.Expr(fmt.Sprintf("%s %s NULLS LAST", s.C(column), direction)))
	}
}

// Find loads one task with its project, assignee and creator, if the scope allows it.
func (r *TaskRepository) Find(ctx context.Context, scope ProjectScope, id uuid.UUID) (*ent.Task, error) {
	return r.client.Task.Query().
		Where(task.ID(id), task.TenantID(scope.TenantID), task.HasProjectWith(scope.predicate())).
		WithProject().WithAssignee().WithCreatedBy().
		Only(ctx)
}

// Create saves a new task in a project of the organization.
func (r *TaskRepository) Create(ctx context.Context, tenantID, projectID, createdBy uuid.UUID, data TaskData) (*ent.Task, error) {
	return r.client.Task.Create().
		SetTenantID(tenantID).
		SetProjectID(projectID).
		SetCreatedByID(createdBy).
		SetTitle(data.Title).
		SetDescription(data.Description).
		SetStatus(data.Status).
		SetPriority(data.Priority).
		SetNillableDueDate(data.DueDate).
		SetNillableAssigneeID(data.AssigneeID).
		SetNillableCompletedAt(data.CompletedAt).
		Save(ctx)
}

// Update saves all editable fields and reports whether the task was found.
func (r *TaskRepository) Update(ctx context.Context, tenantID, id uuid.UUID, data TaskData) (bool, error) {
	update := r.client.Task.Update().
		Where(task.ID(id), task.TenantID(tenantID)).
		SetTitle(data.Title).
		SetDescription(data.Description).
		SetStatus(data.Status).
		SetPriority(data.Priority)
	if data.DueDate != nil {
		update.SetDueDate(*data.DueDate)
	} else {
		update.ClearDueDate()
	}
	if data.AssigneeID != nil {
		update.SetAssigneeID(*data.AssigneeID)
	} else {
		update.ClearAssigneeID()
	}
	if data.CompletedAt != nil {
		update.SetCompletedAt(*data.CompletedAt)
	} else {
		update.ClearCompletedAt()
	}
	count, err := update.Save(ctx)
	return count > 0, err
}

// SetStatus changes only the status, and the completion time that belongs to it.
func (r *TaskRepository) SetStatus(ctx context.Context, tenantID, id uuid.UUID, status domain.TaskStatus, completedAt *time.Time) (bool, error) {
	update := r.client.Task.Update().
		Where(task.ID(id), task.TenantID(tenantID)).
		SetStatus(status)
	if completedAt != nil {
		update.SetCompletedAt(*completedAt)
	} else {
		update.ClearCompletedAt()
	}
	count, err := update.Save(ctx)
	return count > 0, err
}

// Delete removes the task. The database also removes its comments and file records.
func (r *TaskRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	count, err := r.client.Task.Delete().
		Where(task.ID(id), task.TenantID(tenantID)).
		Exec(ctx)
	return count > 0, err
}

// UnassignInProject takes a person off all their tasks in a project, for when they
// leave the project. The tasks stay, and somebody else can take them over.
func (r *TaskRepository) UnassignInProject(ctx context.Context, tenantID, projectID, userID uuid.UUID) error {
	return r.client.Task.Update().
		Where(task.TenantID(tenantID), task.ProjectID(projectID), task.AssigneeID(userID)).
		ClearAssigneeID().
		Exec(ctx)
}

// StatusCounts returns how many tasks of the scope are in each status. With an
// assignee, only that person's tasks are counted. One grouped query, whatever the size.
func (r *TaskRepository) StatusCounts(ctx context.Context, scope ProjectScope, assigneeID *uuid.UUID) (map[domain.TaskStatus]int, error) {
	query := r.client.Task.Query().Where(task.TenantID(scope.TenantID), task.HasProjectWith(scope.predicate()))
	if assigneeID != nil {
		query = query.Where(task.AssigneeID(*assigneeID))
	}
	var rows []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	if err := query.GroupBy(task.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	counts := make(map[domain.TaskStatus]int, len(rows))
	for _, row := range rows {
		counts[domain.TaskStatus(row.Status)] = row.Count
	}
	return counts, nil
}
