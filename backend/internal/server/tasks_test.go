package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
)

// taskBody is a valid "create task" request that tests change one field of.
func taskBody(projectID uuid.UUID, overrides map[string]any) map[string]any {
	body := map[string]any{
		"projectId": projectID.String(), "title": "Design the login screen", "description": "Follow the brand guide.",
		"status": "todo", "priority": "medium",
	}
	for key, value := range overrides {
		body[key] = value
	}
	return body
}

// createTask sends a request that must succeed.
func (a *testApp) createTask(token string, projectID uuid.UUID, overrides map[string]any) dto.TaskResponse {
	a.t.Helper()
	response := a.send("POST", "/api/v1/tasks", token, taskBody(projectID, overrides))
	expectStatus(a.t, response, http.StatusCreated)
	return decode[dto.TaskResponse](a.t, response)
}

func (a *testApp) taskPath(id uuid.UUID) string { return "/api/v1/tasks/" + id.String() }

// taskFixture is a project of the Project Manager with the Team Member as its member,
// and a second Team Member who has nothing to do with it.
type taskFixture struct {
	manager, member, outsider string // tokens
	managerID, memberID       uuid.UUID
	project                   dto.ProjectDetailResponse
}

func newTaskFixture(app *testApp) taskFixture {
	app.addPerson("outsider@acme.test", domain.RoleTeamMember, app.acme)
	f := taskFixture{
		manager:   app.login("project_manager@acme.test").Token,
		member:    app.login("team_member@acme.test").Token,
		outsider:  app.login("outsider@acme.test").Token,
		managerID: app.userID("project_manager@acme.test"),
		memberID:  app.userID("team_member@acme.test"),
	}
	f.project = app.createProject(f.manager, nil)
	expectStatus(app.t, app.send("POST", app.projectPath(f.project.ID)+"/members", f.manager,
		map[string]any{"userId": f.memberID.String()}), http.StatusNoContent)
	return f
}

func titles(page dto.TaskPage) string {
	var out []string
	for _, item := range page.Items {
		out = append(out, item.Title)
	}
	return strings.Join(out, ",")
}

func TestTaskEndpointsAreOnlyForMembersOfAnOrganization(t *testing.T) {
	app := newTestApp(t)
	root := app.login("root@platform.test").Token
	someID := uuid.NewString()

	endpoints := []struct{ method, path string }{
		{"GET", "/api/v1/tasks"}, {"POST", "/api/v1/tasks"}, {"GET", "/api/v1/tasks/" + someID},
		{"PUT", "/api/v1/tasks/" + someID}, {"PATCH", "/api/v1/tasks/" + someID + "/status"},
		{"DELETE", "/api/v1/tasks/" + someID},
	}
	for _, endpoint := range endpoints {
		if code := app.send(endpoint.method, endpoint.path, root, taskBody(uuid.New(), nil)).Code; code != http.StatusForbidden {
			t.Errorf("Super Admin %s %s: status = %d, want 403", endpoint.method, endpoint.path, code)
		}
		if code := app.send(endpoint.method, endpoint.path, "", nil).Code; code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: status = %d, want 401", endpoint.method, endpoint.path, code)
		}
	}
}

func TestCreateTask(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	f := newTaskFixture(app)
	admin := app.adminToken("acme")

	// The manager creates a task for a member. The body names another organization,
	// which has no effect.
	created := app.createTask(f.manager, f.project.ID, map[string]any{
		"assigneeId": f.memberID.String(), "dueDate": "2027-01-15", "priority": "high",
		"tenantId": app.globex.ID, "tenant_id": app.globex.ID,
	})
	if created.Title != "Design the login screen" || created.Status != domain.TaskTodo || created.Priority != domain.PriorityHigh ||
		created.DueDate == nil || *created.DueDate != "2027-01-15" || created.Overdue || created.Project.ID != f.project.ID ||
		created.Assignee == nil || created.Assignee.ID != f.memberID || created.CreatedBy.ID != f.managerID {
		t.Errorf("unexpected task: %+v", created)
	}
	if got := app.client.Task.GetX(ctx, created.ID); got.TenantID != app.acme.ID {
		t.Error("the task was created in another organization")
	}
	if !created.Access.Edit || !created.Access.Delete || !created.Access.ChangeStatus {
		t.Errorf("access = %+v", created.Access)
	}

	// The project counts it.
	detail := decode[dto.ProjectDetailResponse](t, app.do("GET", app.projectPath(f.project.ID), f.manager, ""))
	if detail.TaskCount != 1 || detail.DoneCount != 0 {
		t.Errorf("project counts = %d tasks, %d done", detail.TaskCount, detail.DoneCount)
	}

	// The assignee may be the manager, and nobody is fine too.
	app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.managerID.String()})
	app.createTask(admin, f.project.ID, nil)

	// A member has no permission to create tasks, until the administrator gives it.
	expectStatus(t, app.send("POST", "/api/v1/tasks", f.member, taskBody(f.project.ID, nil)), http.StatusForbidden)
	app.setPermissions(admin, "team_member", []string{"task.create"})
	app.createTask(f.member, f.project.ID, nil)
	// ...but only in projects they can see.
	otherProject := app.createProject(admin, map[string]any{"name": "Private"})
	expectStatus(t, app.send("POST", "/api/v1/tasks", f.member, taskBody(otherProject.ID, nil)), http.StatusUnprocessableEntity)

	if n := app.client.AuditLog.Query().Where(auditlog.Action("task.created"), auditlog.TenantID(app.acme.ID)).CountX(ctx); n != 4 {
		t.Errorf("history entries = %d, want 4", n)
	}
}

func TestCreateTaskRejectsBadInput(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	admin := app.adminToken("acme")
	globexProject := app.createProject(app.adminToken("globex"), nil)
	app.addPerson("inactive@acme.test", domain.RoleTeamMember, app.acme)
	inactiveID := app.userID("inactive@acme.test")
	expectStatus(t, app.send("POST", app.projectPath(f.project.ID)+"/members", f.manager, map[string]any{"userId": inactiveID.String()}), http.StatusNoContent)
	app.client.User.UpdateOneID(inactiveID).SetStatus(domain.AccountInactive).ExecX(context.Background())
	privateProject := app.createProject(admin, map[string]any{"name": "Private"})

	tests := []struct {
		name      string
		projectID uuid.UUID
		overrides map[string]any
		field     string
	}{
		{"blank title", f.project.ID, map[string]any{"title": "  "}, "title"},
		{"title too long", f.project.ID, map[string]any{"title": strings.Repeat("a", 201)}, "title"},
		{"unknown status", f.project.ID, map[string]any{"status": "blocked"}, "status"},
		{"unknown priority", f.project.ID, map[string]any{"priority": "whenever"}, "priority"},
		{"not a date", f.project.ID, map[string]any{"dueDate": "soon"}, "dueDate"},
		{"impossible date", f.project.ID, map[string]any{"dueDate": "2026-02-30"}, "dueDate"},
		{"assignee is not an ID", f.project.ID, map[string]any{"assigneeId": "me"}, "assigneeId"},
		{"assignee is not in the project", f.project.ID, map[string]any{"assigneeId": app.userID("outsider@acme.test").String()}, "assigneeId"},
		{"assignee of another organization", f.project.ID, map[string]any{"assigneeId": app.userID("team_member@globex.test").String()}, "assigneeId"},
		{"assignee does not exist", f.project.ID, map[string]any{"assigneeId": uuid.NewString()}, "assigneeId"},
		{"assignee is inactive", f.project.ID, map[string]any{"assigneeId": inactiveID.String()}, "assigneeId"},
		{"project of another organization", globexProject.ID, nil, "projectId"},
		{"project that does not exist", uuid.New(), nil, "projectId"},
		{"project the user cannot see", privateProject.ID, nil, "projectId"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := app.send("POST", "/api/v1/tasks", f.manager, taskBody(tt.projectID, tt.overrides))
			expectStatus(t, response, http.StatusUnprocessableEntity)
			if decode[dto.ErrorResponse](t, response).Error.Fields[tt.field] == "" {
				t.Errorf("no message for %q: %s", tt.field, response.Body)
			}
		})
	}

	// A missing or broken project ID is refused before anything else.
	body := taskBody(f.project.ID, nil)
	delete(body, "projectId")
	expectStatus(t, app.send("POST", "/api/v1/tasks", f.manager, body), http.StatusUnprocessableEntity)
	if n := app.client.Task.Query().CountX(context.Background()); n != 0 {
		t.Errorf("tasks = %d, want 0: a refused request created a task", n)
	}
}

func TestRemovedTaskPermissionStopsWorkingAtOnce(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	admin := app.adminToken("acme")

	app.createTask(f.manager, f.project.ID, nil)
	app.setPermissions(admin, "project_manager", []string{"project.create"}) // takes the task permissions away
	expectStatus(t, app.send("POST", "/api/v1/tasks", f.manager, taskBody(f.project.ID, nil)), http.StatusForbidden)
}

func TestTaskVisibility(t *testing.T) {
	a := newTestApp(t)
	f := newTaskFixture(a)
	admin := a.adminToken("acme")
	globexAdmin := a.adminToken("globex")

	visibleTask := a.createTask(f.manager, f.project.ID, map[string]any{"title": "In the project"})
	privateProject := a.createProject(admin, map[string]any{"name": "Private"})
	privateTask := a.createTask(admin, privateProject.ID, map[string]any{"title": "In the private project"})
	foreignProject := a.createProject(globexAdmin, nil)
	foreignTask := a.createTask(globexAdmin, foreignProject.ID, map[string]any{"title": "In Globex"})

	list := func(token string) string {
		response := a.do("GET", "/api/v1/tasks?sort=title&direction=asc", token, "")
		expectStatus(t, response, http.StatusOK)
		return titles(decode[dto.TaskPage](t, response))
	}
	if got := list(admin); got != "In the private project,In the project" {
		t.Errorf("admin sees %q", got)
	}
	for name, token := range map[string]string{"manager": f.manager, "member": f.member} {
		if got := list(token); got != "In the project" {
			t.Errorf("%s sees %q", name, got)
		}
	}
	if got := list(f.outsider); got != "" {
		t.Errorf("a person outside the project sees %q", got)
	}
	if got := list(globexAdmin); got != "In Globex" {
		t.Errorf("another organization sees %q", got)
	}

	// A task that is not visible answers 404, like one that does not exist.
	status := func(token string, id uuid.UUID) int { return a.do("GET", a.taskPath(id), token, "").Code }
	for _, token := range []string{f.manager, f.member, f.outsider} {
		if code := status(token, privateTask.ID); code != http.StatusNotFound {
			t.Errorf("task of an invisible project: status = %d, want 404", code)
		}
	}
	for _, token := range []string{admin, f.manager} {
		if code := status(token, foreignTask.ID); code != http.StatusNotFound {
			t.Errorf("task of another organization: status = %d, want 404", code)
		}
	}
	if code := status(globexAdmin, visibleTask.ID); code != http.StatusNotFound {
		t.Errorf("Globex reads an Acme task: status = %d, want 404", code)
	}
	if code := status(f.outsider, visibleTask.ID); code != http.StatusNotFound {
		t.Errorf("outsider: status = %d, want 404", code)
	}
	if code := status(f.member, visibleTask.ID); code != http.StatusOK {
		t.Errorf("member: status = %d, want 200", code)
	}
	expectStatus(t, a.do("GET", "/api/v1/tasks/not-an-id", admin, ""), http.StatusNotFound)
}

func TestUpdateTask(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	f := newTaskFixture(app)
	globexAdmin := app.adminToken("globex")
	created := app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String()})
	path := app.taskPath(created.ID)
	other := app.createProject(app.adminToken("acme"), map[string]any{"name": "Other"})

	update := func(overrides map[string]any) map[string]any {
		body := taskBody(f.project.ID, map[string]any{"title": "Edited", "priority": "urgent", "dueDate": "2027-02-01", "assigneeId": f.managerID.String()})
		delete(body, "projectId")
		for key, value := range overrides {
			body[key] = value
		}
		return body
	}

	// The manager edits the task. The body names another project, which is ignored.
	response := app.send("PUT", path, f.manager, update(map[string]any{"projectId": other.ID.String()}))
	expectStatus(t, response, http.StatusOK)
	got := decode[dto.TaskResponse](t, response)
	if got.Title != "Edited" || got.Priority != domain.PriorityUrgent || got.Assignee == nil || got.Assignee.ID != f.managerID || got.Project.ID != f.project.ID {
		t.Errorf("unexpected task: %+v", got)
	}

	// Leaving the assignee and the due date out clears them.
	cleared := decode[dto.TaskResponse](t, app.send("PUT", path, f.manager, update(map[string]any{"assigneeId": "", "dueDate": ""})))
	if cleared.Assignee != nil || cleared.DueDate != nil {
		t.Errorf("not cleared: %+v", cleared)
	}

	// Done and open again: the completion time follows the status.
	done := decode[dto.TaskResponse](t, app.send("PUT", path, f.manager, update(map[string]any{"status": "done"})))
	if done.CompletedAt == nil || done.Status != domain.TaskDone {
		t.Errorf("a done task needs a completion time: %+v", done)
	}
	reopened := decode[dto.TaskResponse](t, app.send("PUT", path, f.manager, update(map[string]any{"status": "in_review"})))
	if reopened.CompletedAt != nil {
		t.Errorf("an open task must not have a completion time: %+v", reopened)
	}

	// A member can see the task, but may not edit it. A stranger cannot see it at all.
	expectStatus(t, app.send("PUT", path, f.member, update(nil)), http.StatusForbidden)
	expectStatus(t, app.send("PUT", path, f.outsider, update(nil)), http.StatusNotFound)
	expectStatus(t, app.send("PUT", path, globexAdmin, update(map[string]any{"title": "Hacked"})), http.StatusNotFound)
	if app.client.Task.GetX(ctx, created.ID).Title != "Edited" {
		t.Error("a refused request changed the task")
	}

	// Invalid input is refused and nothing changes.
	expectStatus(t, app.send("PUT", path, f.manager, update(map[string]any{"assigneeId": app.userID("outsider@acme.test").String()})), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("PUT", path, f.manager, update(map[string]any{"title": ""})), http.StatusUnprocessableEntity)
	if app.client.Task.GetX(ctx, created.ID).Title != "Edited" {
		t.Error("a refused update changed the task")
	}
}

func TestChangeTaskStatus(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	f := newTaskFixture(app)
	mine := app.createTask(f.manager, f.project.ID, map[string]any{"title": "Mine", "assigneeId": f.memberID.String()})
	managers := app.createTask(f.manager, f.project.ID, map[string]any{"title": "The manager's", "assigneeId": f.managerID.String()})
	free := app.createTask(f.manager, f.project.ID, map[string]any{"title": "Nobody's"})
	setStatus := func(token string, id uuid.UUID, status string) *httpResult {
		return &httpResult{app.send("PATCH", app.taskPath(id)+"/status", token, map[string]any{"status": status})}
	}

	// The person who has the task changes its status without any permission.
	response := setStatus(f.member, mine.ID, "done")
	expectStatus(t, response.ResponseRecorder, http.StatusOK)
	if got := decode[dto.TaskResponse](t, response.ResponseRecorder); got.Status != domain.TaskDone || got.CompletedAt == nil || !got.Access.ChangeStatus || got.Access.Edit {
		t.Errorf("unexpected task: %+v", got)
	}
	expectStatus(t, setStatus(f.member, mine.ID, "in_progress").ResponseRecorder, http.StatusOK)
	if app.client.Task.GetX(ctx, mine.ID).CompletedAt != nil {
		t.Error("a task that is open again still has a completion time")
	}

	// Tasks of other people, and tasks that nobody has, are not theirs to change.
	expectStatus(t, setStatus(f.member, managers.ID, "done").ResponseRecorder, http.StatusForbidden)
	expectStatus(t, setStatus(f.member, free.ID, "done").ResponseRecorder, http.StatusForbidden)
	expectStatus(t, setStatus(f.outsider, mine.ID, "done").ResponseRecorder, http.StatusNotFound)
	// The manager has the permission to edit tasks, so any task is theirs to change.
	expectStatus(t, setStatus(f.manager, free.ID, "in_review").ResponseRecorder, http.StatusOK)
	expectStatus(t, setStatus(f.manager, mine.ID, "not-a-status").ResponseRecorder, http.StatusUnprocessableEntity)

	// Only real changes are written to the history.
	expectStatus(t, setStatus(f.manager, free.ID, "in_review").ResponseRecorder, http.StatusOK)
	if n := app.client.AuditLog.Query().Where(auditlog.Action("task.status_changed"), auditlog.EntityID(free.ID)).CountX(ctx); n != 1 {
		t.Errorf("history entries for the task = %d, want 1", n)
	}
}

func TestDeleteTask(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	f := newTaskFixture(app)
	created := app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String()})
	path := app.taskPath(created.ID)
	app.client.Comment.Create().SetTenantID(app.acme.ID).SetTaskID(created.ID).SetAuthorID(f.managerID).SetBody("Hello").ExecX(ctx)

	// Even the person who has the task may not delete it.
	expectStatus(t, app.do("DELETE", path, f.member, ""), http.StatusForbidden)
	expectStatus(t, app.do("DELETE", path, f.outsider, ""), http.StatusNotFound)
	expectStatus(t, app.do("DELETE", path, app.adminToken("globex"), ""), http.StatusNotFound)
	if !app.client.Task.Query().Where(task.ID(created.ID)).ExistX(ctx) {
		t.Fatal("a refused request deleted the task")
	}

	expectStatus(t, app.do("DELETE", path, f.manager, ""), http.StatusNoContent)
	if app.client.Comment.Query().ExistX(ctx) {
		t.Error("the comments of the task remain")
	}
	expectStatus(t, app.do("DELETE", path, f.manager, ""), http.StatusNotFound)

	entry := app.client.AuditLog.Query().Where(auditlog.Action("task.deleted")).OnlyX(ctx)
	if entry.Details["title"] != "Design the login screen" || *entry.TenantID != app.acme.ID {
		t.Errorf("unexpected history entry: %+v", entry)
	}
}

func TestListTasks(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")

	// A: low, to do, overdue, the member's. B: urgent, in progress, the manager's.
	// C: medium, done, due in the past, nobody's. D: high, to do, no due date.
	a := app.createTask(f.manager, f.project.ID, map[string]any{"title": "A", "priority": "low", "dueDate": yesterday, "assigneeId": f.memberID.String()})
	app.createTask(f.manager, f.project.ID, map[string]any{"title": "B", "priority": "urgent", "status": "in_progress", "dueDate": tomorrow, "assigneeId": f.managerID.String(), "description": "Warehouse scanners"})
	app.createTask(f.manager, f.project.ID, map[string]any{"title": "C", "priority": "medium", "status": "done", "dueDate": yesterday})
	app.createTask(f.manager, f.project.ID, map[string]any{"title": "D", "priority": "high"})
	if !a.Overdue {
		t.Error("a task that is due yesterday must be overdue")
	}

	list := func(token, query string) dto.TaskPage {
		response := app.do("GET", "/api/v1/tasks"+query, token, "")
		expectStatus(t, response, http.StatusOK)
		return decode[dto.TaskPage](t, response)
	}
	managerList := func(query string) string { return titles(list(f.manager, query)) }

	// My Tasks. The assignee in the query is ignored when "mine" is set.
	if got := titles(list(f.member, "?mine=true")); got != "A" {
		t.Errorf("my tasks (member): %q", got)
	}
	if got := managerList("?mine=true&assigneeId=" + f.memberID.String()); got != "B" {
		t.Errorf("my tasks must not follow the assigneeId of somebody else: %q", got)
	}
	if got := managerList("?assigneeId=" + f.memberID.String() + "&sort=title&direction=asc"); got != "A" {
		t.Errorf("by assignee: %q", got)
	}

	// Filters and search.
	if got := managerList("?overdue=true"); got != "A" { // C is overdue by date but done
		t.Errorf("overdue: %q", got)
	}
	if got := managerList("?status=todo&sort=title&direction=asc"); got != "A,D" {
		t.Errorf("status: %q", got)
	}
	if got := managerList("?priority=urgent"); got != "B" {
		t.Errorf("priority: %q", got)
	}
	if got := managerList("?search=SCANNERS"); got != "B" {
		t.Errorf("search in the description: %q", got)
	}
	if got := managerList("?projectId=" + f.project.ID.String() + "&sort=title&direction=asc"); got != "A,B,C,D" {
		t.Errorf("by project: %q", got)
	}
	if got := managerList("?projectId=" + uuid.NewString()); got != "" {
		t.Errorf("another project: %q", got)
	}

	// Sorting by importance, by stage, and by date with the empty dates at the end.
	for query, want := range map[string]string{
		"?sort=priority&direction=desc": "B,D,C,A",
		"?sort=priority&direction=asc":  "A,C,D,B",
		"?sort=status&direction=asc":    "A,D,B,C",
		"?sort=dueDate&direction=asc":   "A,C,B,D",
		"?sort=dueDate&direction=desc":  "B,A,C,D", // D has no date and stays last
		"?sort=title&direction=desc":    "D,C,B,A",
	} {
		if got := managerList(query); got != want {
			t.Errorf("%s: %q, want %q", query, got, want)
		}
	}

	// Overdue is shown for open tasks only.
	for _, item := range list(f.manager, "?sort=title&direction=asc").Items {
		if want := item.Title == "A"; item.Overdue != want {
			t.Errorf("task %s: overdue = %v, want %v", item.Title, item.Overdue, want)
		}
	}

	if got := list(f.manager, "?page=2&pageSize=3&sort=title&direction=asc"); got.Total != 4 || len(got.Items) != 1 || got.Items[0].Title != "D" {
		t.Errorf("paging: %+v", got)
	}
	for _, query := range []string{"?sort=created_by_id", "?sort=title%3BDROP%20TABLE%20tasks", "?status=blocked", "?priority=huge", "?projectId=x", "?assigneeId=x", "?pageSize=500", "?page=0"} {
		if code := app.do("GET", "/api/v1/tasks"+query, f.manager, "").Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", query, code)
		}
	}
}

func TestLeavingAProjectFreesTheTasks(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	f := newTaskFixture(app)
	admin := app.adminToken("acme")
	memberTask := app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String()})
	managerTask := app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.managerID.String()})
	assignee := func(id uuid.UUID) *uuid.UUID { return app.client.Task.GetX(ctx, id).AssigneeID }

	// A member who is removed from the project cannot keep its tasks.
	expectStatus(t, app.do("DELETE", app.projectPath(f.project.ID)+"/members/"+f.memberID.String(), f.manager, ""), http.StatusNoContent)
	if assignee(memberTask.ID) != nil {
		t.Error("a removed member still has a task")
	}

	// The same for a manager who is replaced.
	app.addPerson("pm2@acme.test", domain.RoleProjectManager, app.acme)
	expectStatus(t, app.send("PUT", app.projectPath(f.project.ID), admin,
		projectBody(map[string]any{"managerId": app.userID("pm2@acme.test").String()})), http.StatusOK)
	if assignee(managerTask.ID) != nil {
		t.Error("the old manager still has a task")
	}
}
