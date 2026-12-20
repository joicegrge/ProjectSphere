package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// dashboardListSize is how many items each list on the dashboard shows.
const dashboardListSize = 5

// DashboardService collects the numbers of the start page of an organization member.
//
// Everything is limited to what the user may see: an Organization Admin counts the
// whole organization, everybody else counts the projects they manage or belong to. It
// reuses the project and task lists, so the visibility rules exist in one place only.
type DashboardService struct {
	store    *repositories.Store
	authz    *Authorizer
	projects *ProjectService
	tasks    *TaskService
}

// NewDashboardService creates the service.
func NewDashboardService(store *repositories.Store, authz *Authorizer, projects *ProjectService, tasks *TaskService) *DashboardService {
	return &DashboardService{store: store, authz: authz, projects: projects, tasks: tasks}
}

// Dashboard is everything the start page shows.
type Dashboard struct {
	ProjectsByStatus map[domain.ProjectStatus]int
	TasksByStatus    map[domain.TaskStatus]int
	MyTasksByStatus  map[domain.TaskStatus]int
	OverdueTotal     int
	OverdueTasks     []TaskView
	ActiveProjects   []ProjectSummary
	// RecentActivity is filled only for people who may read the audit log.
	RecentActivity []*ent.AuditLog
	CanSeeActivity bool
}

// Get collects the dashboard of the user.
func (s *DashboardService) Get(ctx context.Context, identity domain.Identity, tenantID uuid.UUID) (Dashboard, error) {
	scope := scopeOf(identity, tenantID)
	var out Dashboard
	var err error

	if out.ProjectsByStatus, err = s.store.Projects.StatusCounts(ctx, scope); err != nil {
		return out, fmt.Errorf("count projects: %w", err)
	}
	if out.TasksByStatus, err = s.store.Tasks.StatusCounts(ctx, scope, nil); err != nil {
		return out, fmt.Errorf("count tasks: %w", err)
	}
	if out.MyTasksByStatus, err = s.store.Tasks.StatusCounts(ctx, scope, &identity.UserID); err != nil {
		return out, fmt.Errorf("count my tasks: %w", err)
	}

	overdue, err := s.tasks.List(ctx, identity, tenantID, repositories.TaskFilter{
		Paging:  repositories.Paging{Page: 1, PageSize: dashboardListSize},
		Overdue: true, SortBy: "dueDate",
	})
	if err != nil {
		return out, err
	}
	out.OverdueTasks, out.OverdueTotal = overdue.Items, overdue.Total

	active, err := s.projects.List(ctx, identity, tenantID, repositories.ProjectFilter{
		Paging: repositories.Paging{Page: 1, PageSize: dashboardListSize},
		Status: domain.ProjectActive, SortBy: "endDate",
	})
	if err != nil {
		return out, err
	}
	out.ActiveProjects = active.Items

	// The history shows what everybody did, so it needs the same permission as the
	// audit log page. Without it the list is simply left out.
	if out.CanSeeActivity, err = s.authz.Has(ctx, identity, domain.PermAuditView); err != nil {
		return out, err
	}
	if out.CanSeeActivity {
		out.RecentActivity, _, err = s.store.Audit.ForOrganization(ctx, tenantID,
			repositories.AuditFilter{}, repositories.Paging{Page: 1, PageSize: dashboardListSize})
		if err != nil {
			return out, fmt.Errorf("load recent activity: %w", err)
		}
	}
	return out, nil
}
