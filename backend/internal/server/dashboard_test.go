package server

import (
	"net/http"
	"testing"
	"time"

	"projectsphere/backend/internal/dto"
)

func (a *testApp) dashboard(token string) dto.DashboardResponse {
	a.t.Helper()
	response := a.do("GET", "/api/v1/dashboard", token, "")
	expectStatus(a.t, response, http.StatusOK)
	return decode[dto.DashboardResponse](a.t, response)
}

func TestDashboardIsOnlyForMembersOfAnOrganization(t *testing.T) {
	app := newTestApp(t)
	expectStatus(t, app.do("GET", "/api/v1/dashboard", "", ""), http.StatusUnauthorized)
	expectStatus(t, app.do("GET", "/api/v1/dashboard", app.login("root@platform.test").Token, ""), http.StatusForbidden)
}

func TestDashboardNumbersFollowWhatTheUserMaySee(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	admin := app.adminToken("acme")
	yesterday := time.Now().AddDate(0, 0, -2).Format("2006-01-02")

	app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String(), "dueDate": yesterday})
	app.createTask(f.manager, f.project.ID, map[string]any{"status": "done"})
	app.createTask(f.manager, f.project.ID, nil)

	// A second project that the member is not part of.
	hidden := app.createProject(f.manager, nil)
	app.createTask(f.manager, hidden.ID, map[string]any{"dueDate": yesterday})

	// The member sees only the project they belong to.
	member := app.dashboard(f.member)
	if got := member.TasksByStatus; got["todo"] != 2 || got["done"] != 1 || got["in_progress"] != 0 {
		t.Errorf("member tasks = %v", got)
	}
	if member.MyTasksByStatus["todo"] != 1 || member.OverdueTotal != 1 || len(member.OverdueTasks) != 1 {
		t.Errorf("member own = %v overdue = %d", member.MyTasksByStatus, member.OverdueTotal)
	}
	if member.RecentActivity != nil {
		t.Error("a member sees the activity history")
	}

	// The Organization Admin sees everything.
	all := app.dashboard(admin)
	if all.TasksByStatus["todo"] != 3 || all.OverdueTotal != 2 || len(all.RecentActivity) == 0 {
		t.Errorf("admin = %+v", all)
	}
	if sum := all.ProjectsByStatus["planning"] + all.ProjectsByStatus["active"]; sum != 2 {
		t.Errorf("projects = %v", all.ProjectsByStatus)
	}
	// Statuses without items are still listed with 0.
	if v, ok := all.TasksByStatus["in_review"]; !ok || v != 0 {
		t.Errorf("in_review missing: %v", all.TasksByStatus)
	}

	// Another organization sees nothing of it.
	other := app.dashboard(app.adminToken("globex"))
	if other.OverdueTotal != 0 || other.TasksByStatus["todo"] != 0 || len(other.ActiveProjects) != 0 {
		t.Errorf("globex sees %+v", other)
	}
}

func TestDashboardActivityNeedsThePermission(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	app.setPermissions(app.adminToken("acme"), "project_manager", []string{"task.create"})
	if app.dashboard(f.manager).RecentActivity != nil {
		t.Error("activity shown without the permission audit.view")
	}
}
