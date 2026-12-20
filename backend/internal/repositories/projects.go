package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/domain"
)

// ProjectRepository reads and writes projects and their members.
//
// Every method filters by the tenant ID, including the updates and deletes. The
// methods that read projects for a user also take a ProjectScope, which limits the
// result to the projects that this user may see.
type ProjectRepository struct{ client *ent.Client }

// ProjectScope says which projects of an organization a user may see.
type ProjectScope struct {
	TenantID uuid.UUID
	UserID   uuid.UUID
	// All is true for the Organization Admin. Everybody else sees only the projects
	// that they manage or belong to.
	All bool
}

// predicate turns the scope into a condition of the database query.
func (s ProjectScope) predicate() predicate.Project {
	if s.All {
		return project.TenantID(s.TenantID)
	}
	return project.And(
		project.TenantID(s.TenantID),
		project.Or(
			project.ManagerID(s.UserID),
			project.HasMembersWith(projectmember.UserID(s.UserID)),
		),
	)
}

// ProjectFilter describes a page of the project list.
type ProjectFilter struct {
	Paging
	Scope      ProjectScope
	Search     string // part of the name or description
	Status     domain.ProjectStatus
	Priority   domain.Priority
	SortBy     string // name, status, priority, startDate, endDate or createdAt
	Descending bool
}

// ProjectData holds the fields of a project that a user may set.
type ProjectData struct {
	Name        string
	Description string
	Status      domain.ProjectStatus
	Priority    domain.Priority
	StartDate   time.Time
	EndDate     *time.Time
	ManagerID   uuid.UUID
}

// ProjectCounts are the numbers shown next to a project in a list.
type ProjectCounts struct{ Members, Tasks, Done int }

// plainSortColumns can be sorted by their own value. A column name from the request
// never reaches the SQL text.
var plainSortColumns = map[string]string{
	"name":      project.FieldName,
	"startDate": project.FieldStartDate,
	"endDate":   project.FieldEndDate,
	"createdAt": project.FieldCreatedAt,
}

// Priorities and statuses are sorted by importance and by stage, not alphabetically.
var (
	priorityOrder = []string{
		string(domain.PriorityLow), string(domain.PriorityMedium),
		string(domain.PriorityHigh), string(domain.PriorityUrgent),
	}
	statusOrder = []string{
		string(domain.ProjectPlanning), string(domain.ProjectActive), string(domain.ProjectOnHold),
		string(domain.ProjectCompleted), string(domain.ProjectCancelled),
	}
)

// List returns one page of the projects that the scope allows, and the total number
// of matches.
func (r *ProjectRepository) List(ctx context.Context, f ProjectFilter) ([]*ent.Project, int, error) {
	query := r.client.Project.Query().Where(f.Scope.predicate())
	if f.Search != "" {
		query.Where(project.Or(
			project.NameContainsFold(f.Search),
			project.DescriptionContainsFold(f.Search),
		))
	}
	if f.Status != "" {
		query.Where(project.StatusEQ(f.Status))
	}
	if f.Priority != "" {
		query.Where(project.PriorityEQ(f.Priority))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var order func(*sql.Selector)
	switch f.SortBy {
	case "priority":
		order = rankOrder(project.FieldPriority, priorityOrder, f.Descending)
	case "status":
		order = rankOrder(project.FieldStatus, statusOrder, f.Descending)
	default:
		order = orderBy(plainSortColumns, f.SortBy, project.FieldCreatedAt, f.Descending)
	}
	projects, err := query.
		Order(order, project.ByID()).
		Offset(f.offset()).Limit(f.PageSize).
		WithManager().
		All(ctx)
	return projects, total, err
}

// rankOrder sorts a column by the position of its value in an ordered list. Both the
// column and the list are constants of this program, so the text is safe.
func rankOrder(column string, ordered []string, descending bool) func(*sql.Selector) {
	return func(s *sql.Selector) {
		var cases strings.Builder
		for rank, value := range ordered {
			fmt.Fprintf(&cases, " WHEN '%s' THEN %d", value, rank)
		}
		direction := "ASC"
		if descending {
			direction = "DESC"
		}
		s.OrderExpr(sql.Expr(fmt.Sprintf("CASE %s%s ELSE 0 END %s", s.C(column), cases.String(), direction)))
	}
}

// Find loads one project with its manager and members, if the scope allows it.
func (r *ProjectRepository) Find(ctx context.Context, scope ProjectScope, id uuid.UUID) (*ent.Project, error) {
	return r.client.Project.Query().
		Where(project.ID(id), scope.predicate()).
		WithManager().
		WithMembers(func(q *ent.ProjectMemberQuery) { q.WithUser() }).
		Only(ctx)
}

// Counts returns the numbers of members, tasks and finished tasks of the projects.
func (r *ProjectRepository) Counts(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]ProjectCounts, error) {
	counts := make(map[uuid.UUID]ProjectCounts, len(ids))
	if len(ids) == 0 {
		return counts, nil
	}

	var members []struct {
		ProjectID uuid.UUID `json:"project_id"`
		Count     int       `json:"count"`
	}
	err := r.client.ProjectMember.Query().
		Where(projectmember.TenantID(tenantID), projectmember.ProjectIDIn(ids...)).
		GroupBy(projectmember.FieldProjectID).
		Aggregate(ent.Count()).
		Scan(ctx, &members)
	if err != nil {
		return nil, err
	}
	for _, row := range members {
		entry := counts[row.ProjectID]
		entry.Members = row.Count
		counts[row.ProjectID] = entry
	}

	var tasks []struct {
		ProjectID uuid.UUID `json:"project_id"`
		Status    string    `json:"status"`
		Count     int       `json:"count"`
	}
	err = r.client.Task.Query().
		Where(task.TenantID(tenantID), task.ProjectIDIn(ids...)).
		GroupBy(task.FieldProjectID, task.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &tasks)
	if err != nil {
		return nil, err
	}
	for _, row := range tasks {
		entry := counts[row.ProjectID]
		entry.Tasks += row.Count
		if row.Status == string(domain.TaskDone) {
			entry.Done += row.Count
		}
		counts[row.ProjectID] = entry
	}
	return counts, nil
}

// Create saves a new project in the organization.
func (r *ProjectRepository) Create(ctx context.Context, tenantID uuid.UUID, data ProjectData) (*ent.Project, error) {
	return r.client.Project.Create().
		SetTenantID(tenantID).
		SetName(data.Name).
		SetDescription(data.Description).
		SetStatus(data.Status).
		SetPriority(data.Priority).
		SetStartDate(data.StartDate).
		SetNillableEndDate(data.EndDate).
		SetManagerID(data.ManagerID).
		Save(ctx)
}

// Update saves the changes and reports whether the project was found.
func (r *ProjectRepository) Update(ctx context.Context, tenantID, id uuid.UUID, data ProjectData) (bool, error) {
	update := r.client.Project.Update().
		Where(project.ID(id), project.TenantID(tenantID)).
		SetName(data.Name).
		SetDescription(data.Description).
		SetStatus(data.Status).
		SetPriority(data.Priority).
		SetStartDate(data.StartDate).
		SetManagerID(data.ManagerID)
	if data.EndDate != nil {
		update.SetEndDate(*data.EndDate)
	} else {
		update.ClearEndDate()
	}
	count, err := update.Save(ctx)
	return count > 0, err
}

// Delete removes the project. The database also removes its members, tasks, comments
// and file records.
func (r *ProjectRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	count, err := r.client.Project.Delete().
		Where(project.ID(id), project.TenantID(tenantID)).
		Exec(ctx)
	return count > 0, err
}

// AddMember makes a user a member of the project.
func (r *ProjectRepository) AddMember(ctx context.Context, tenantID, projectID, userID uuid.UUID) error {
	return r.client.ProjectMember.Create().
		SetTenantID(tenantID).SetProjectID(projectID).SetUserID(userID).
		Exec(ctx)
}

// RemoveMember removes a user from the project and reports whether they were a member.
func (r *ProjectRepository) RemoveMember(ctx context.Context, tenantID, projectID, userID uuid.UUID) (bool, error) {
	count, err := r.client.ProjectMember.Delete().
		Where(projectmember.TenantID(tenantID), projectmember.ProjectID(projectID), projectmember.UserID(userID)).
		Exec(ctx)
	return count > 0, err
}

// IsMember reports whether the user is a member of the project.
func (r *ProjectRepository) IsMember(ctx context.Context, tenantID, projectID, userID uuid.UUID) (bool, error) {
	return r.client.ProjectMember.Query().
		Where(projectmember.TenantID(tenantID), projectmember.ProjectID(projectID), projectmember.UserID(userID)).
		Exist(ctx)
}

// Newest returns the latest projects of an organization.
func (r *ProjectRepository) Newest(ctx context.Context, tenantID uuid.UUID, limit int) ([]*ent.Project, error) {
	return r.client.Project.Query().
		Where(project.TenantID(tenantID)).
		Order(ent.Desc(project.FieldCreatedAt)).Limit(limit).
		All(ctx)
}

// Count returns the number of projects of an organization.
func (r *ProjectRepository) Count(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.Project.Query().Where(project.TenantID(tenantID)).Count(ctx)
}

// CountTasks returns the number of tasks of an organization.
func (r *ProjectRepository) CountTasks(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.Task.Query().Where(task.TenantID(tenantID)).Count(ctx)
}

// StatusCounts returns how many projects of the scope are in each status.
func (r *ProjectRepository) StatusCounts(ctx context.Context, scope ProjectScope) (map[domain.ProjectStatus]int, error) {
	var rows []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	err := r.client.Project.Query().Where(scope.predicate()).
		GroupBy(project.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := make(map[domain.ProjectStatus]int, len(rows))
	for _, row := range rows {
		counts[domain.ProjectStatus(row.Status)] = row.Count
	}
	return counts, nil
}
