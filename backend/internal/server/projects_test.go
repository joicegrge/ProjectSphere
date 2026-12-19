package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
)

// projectBody is a valid "create project" request that tests change one field of.
func projectBody(overrides map[string]any) map[string]any {
	body := map[string]any{
		"name": "Customer Portal", "description": "A portal for customers.",
		"status": "active", "priority": "high", "startDate": "2026-12-01", "endDate": "2027-03-31",
	}
	for key, value := range overrides {
		body[key] = value
	}
	return body
}

// createProject sends a request that must succeed.
func (a *testApp) createProject(token string, overrides map[string]any) dto.ProjectDetailResponse {
	a.t.Helper()
	response := a.send("POST", "/api/v1/projects", token, projectBody(overrides))
	expectStatus(a.t, response, http.StatusCreated)
	return decode[dto.ProjectDetailResponse](a.t, response)
}

// addPerson adds a user to an organization and returns their ID.
func (a *testApp) addPerson(email string, role domain.Role, tenant *ent.Tenant) uuid.UUID {
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		a.t.Fatal(err)
	}
	return a.client.User.Create().SetTenantID(tenant.ID).SetFullName("Added " + email).SetEmail(email).
		SetPasswordHash(string(hash)).SetRole(role).SaveX(context.Background()).ID
}

func (a *testApp) projectPath(id uuid.UUID) string { return "/api/v1/projects/" + id.String() }

// grant gives or takes a permission of a role in Acme, the way the admin screen does.
func (a *testApp) setPermissions(token, role string, permissions []string) {
	a.t.Helper()
	expectStatus(a.t, a.send("PUT", "/api/v1/permissions/"+role, token, map[string]any{"permissions": permissions}), http.StatusOK)
}

func TestProjectEndpointsAreOnlyForMembersOfAnOrganization(t *testing.T) {
	app := newTestApp(t)
	root := app.login("root@platform.test").Token
	someID := uuid.NewString()

	endpoints := []struct{ method, path string }{
		{"GET", "/api/v1/projects"}, {"POST", "/api/v1/projects"}, {"GET", "/api/v1/projects/" + someID},
		{"PUT", "/api/v1/projects/" + someID}, {"DELETE", "/api/v1/projects/" + someID},
		{"POST", "/api/v1/projects/" + someID + "/members"},
		{"DELETE", "/api/v1/projects/" + someID + "/members/" + someID}, {"GET", "/api/v1/people"},
	}
	for _, endpoint := range endpoints {
		// The Super Admin belongs to no organization, so none of this is theirs.
		if code := app.send(endpoint.method, endpoint.path, root, projectBody(nil)).Code; code != http.StatusForbidden {
			t.Errorf("Super Admin %s %s: status = %d, want 403", endpoint.method, endpoint.path, code)
		}
		if code := app.send(endpoint.method, endpoint.path, "", nil).Code; code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: status = %d, want 401", endpoint.method, endpoint.path, code)
		}
	}
}

func TestCreateProject(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	admin, manager, member := app.adminToken("acme"), app.login("project_manager@acme.test").Token, app.login("team_member@acme.test").Token
	managerID := app.userID("project_manager@acme.test")

	// A Project Manager creates a project for themself. The body names another
	// organization, which has no effect.
	created := app.createProject(manager, map[string]any{"tenantId": app.globex.ID, "tenant_id": app.globex.ID})
	if created.Manager.ID != managerID || created.Name != "Customer Portal" || created.Status != domain.ProjectActive ||
		created.StartDate != "2026-12-01" || created.EndDate == nil || *created.EndDate != "2027-03-31" {
		t.Errorf("unexpected project: %+v", created)
	}
	if got := app.client.Project.GetX(ctx, created.ID); got.TenantID != app.acme.ID {
		t.Error("the project was created in another organization")
	}
	// By default, Project Managers may edit and add members, but not delete.
	if !created.Access.Edit || !created.Access.ManageMembers || created.Access.Delete {
		t.Errorf("access = %+v", created.Access)
	}

	// The administrator chooses the manager. The end date is optional.
	byAdmin := app.createProject(admin, map[string]any{"managerId": managerID.String(), "endDate": ""})
	if byAdmin.Manager.ID != managerID || byAdmin.EndDate != nil || !byAdmin.Access.Delete {
		t.Errorf("unexpected project: %+v", byAdmin)
	}

	// Things that must be refused.
	someoneElse := app.userID("org_admin@acme.test").String()
	tests := []struct {
		name      string
		token     string
		overrides map[string]any
		want      int
		field     string
	}{
		{"manager chooses another manager", manager, map[string]any{"managerId": someoneElse}, http.StatusForbidden, ""},
		{"team member has no permission", member, nil, http.StatusForbidden, ""},
		{"blank name", admin, map[string]any{"name": "  "}, http.StatusUnprocessableEntity, "name"},
		{"unknown status", admin, map[string]any{"status": "finished"}, http.StatusUnprocessableEntity, "status"},
		{"unknown priority", admin, map[string]any{"priority": "whenever"}, http.StatusUnprocessableEntity, "priority"},
		{"not a date", admin, map[string]any{"startDate": "tomorrow"}, http.StatusUnprocessableEntity, "startDate"},
		{"impossible date", admin, map[string]any{"startDate": "2026-02-31"}, http.StatusUnprocessableEntity, "startDate"},
		{"end before start", admin, map[string]any{"endDate": "2026-11-30"}, http.StatusUnprocessableEntity, "endDate"},
		{"team member as manager", admin, map[string]any{"managerId": app.userID("team_member@acme.test").String()}, http.StatusUnprocessableEntity, "managerId"},
		{"manager of another organization", admin, map[string]any{"managerId": app.userID("project_manager@globex.test").String()}, http.StatusUnprocessableEntity, "managerId"},
		{"manager is not an ID", admin, map[string]any{"managerId": "me"}, http.StatusUnprocessableEntity, "managerId"},
		{"description too long", admin, map[string]any{"description": strings.Repeat("a", 5001)}, http.StatusUnprocessableEntity, "description"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := app.send("POST", "/api/v1/projects", tt.token, projectBody(tt.overrides))
			expectStatus(t, response, tt.want)
			if tt.field != "" && decode[dto.ErrorResponse](t, response).Error.Fields[tt.field] == "" {
				t.Errorf("no message for %q: %s", tt.field, response.Body)
			}
		})
	}
	if n := app.client.Project.Query().CountX(ctx); n != 2 {
		t.Errorf("projects = %d, want 2: a refused request created a project", n)
	}

	// An inactive manager is refused too.
	app.client.User.UpdateOneID(managerID).SetStatus(domain.AccountInactive).ExecX(ctx)
	expectStatus(t, app.send("POST", "/api/v1/projects", admin, projectBody(map[string]any{"managerId": managerID.String()})), http.StatusUnprocessableEntity)

	if n := app.client.AuditLog.Query().Where(auditlog.Action("project.created"), auditlog.TenantID(app.acme.ID)).CountX(ctx); n != 2 {
		t.Errorf("history entries = %d, want 2", n)
	}
}

// TestRemovedPermissionStopsWorkingAtOnce proves that permissions are read from the
// database on every request, not from the token.
func TestRemovedPermissionStopsWorkingAtOnce(t *testing.T) {
	app := newTestApp(t)
	admin, manager := app.adminToken("acme"), app.login("project_manager@acme.test").Token

	expectStatus(t, app.send("POST", "/api/v1/projects", manager, projectBody(nil)), http.StatusCreated)
	app.setPermissions(admin, "project_manager", []string{"task.create"}) // takes project.create away
	expectStatus(t, app.send("POST", "/api/v1/projects", manager, projectBody(nil)), http.StatusForbidden)

	// The same token works again after the permission is given back.
	app.setPermissions(admin, "project_manager", []string{"project.create"})
	expectStatus(t, app.send("POST", "/api/v1/projects", manager, projectBody(nil)), http.StatusCreated)
}

func TestProjectVisibility(t *testing.T) {
	app := newTestApp(t)
	admin, manager, member := app.adminToken("acme"), app.login("project_manager@acme.test").Token, app.login("team_member@acme.test").Token
	globexAdmin := app.adminToken("globex")

	managed := app.createProject(manager, map[string]any{"name": "Managed by the PM"})
	adminsOwn := app.createProject(admin, map[string]any{"name": "Managed by the admin"})
	foreign := app.createProject(globexAdmin, map[string]any{"name": "Globex project"})
	expectStatus(t, app.send("POST", app.projectPath(managed.ID)+"/members", manager,
		map[string]any{"userId": app.userID("team_member@acme.test").String()}), http.StatusNoContent)

	names := func(token string) []string {
		response := app.do("GET", "/api/v1/projects?sort=name&direction=asc", token, "")
		expectStatus(t, response, http.StatusOK)
		var out []string
		for _, item := range decode[dto.ProjectPage](t, response).Items {
			out = append(out, item.Name)
		}
		return out
	}
	status := func(token string, id uuid.UUID) int { return app.do("GET", app.projectPath(id), token, "").Code }

	// The administrator sees every project of the organization, and only those.
	if got := names(admin); len(got) != 2 {
		t.Errorf("admin sees %v", got)
	}
	// Others see the projects they manage or belong to.
	if got := names(manager); len(got) != 1 || got[0] != "Managed by the PM" {
		t.Errorf("manager sees %v", got)
	}
	if got := names(member); len(got) != 1 || got[0] != "Managed by the PM" {
		t.Errorf("member sees %v", got)
	}
	if got := names(globexAdmin); len(got) != 1 || got[0] != "Globex project" {
		t.Errorf("another organization sees %v", got)
	}

	// A project that is not visible answers 404, the same as for one that does not
	// exist. This also holds for the real IDs of another organization's projects.
	for _, token := range []string{manager, member} {
		if code := status(token, adminsOwn.ID); code != http.StatusNotFound {
			t.Errorf("project of somebody else: status = %d, want 404", code)
		}
	}
	for _, token := range []string{admin, manager, member} {
		if code := status(token, foreign.ID); code != http.StatusNotFound {
			t.Errorf("project of another organization: status = %d, want 404", code)
		}
	}
	if code := status(globexAdmin, managed.ID); code != http.StatusNotFound {
		t.Errorf("Globex reads an Acme project: status = %d, want 404", code)
	}
	if code := status(admin, uuid.New()); code != http.StatusNotFound {
		t.Errorf("unknown project: status = %d", code)
	}
	expectStatus(t, app.do("GET", "/api/v1/projects/not-an-id", admin, ""), http.StatusNotFound)

	// A member loses sight of the project when they are removed from it.
	if code := status(member, managed.ID); code != http.StatusOK {
		t.Fatalf("member: status = %d", code)
	}
	expectStatus(t, app.do("DELETE", app.projectPath(managed.ID)+"/members/"+app.userID("team_member@acme.test").String(), manager, ""), http.StatusNoContent)
	if code := status(member, managed.ID); code != http.StatusNotFound {
		t.Errorf("removed member: status = %d, want 404", code)
	}
	if got := names(member); len(got) != 0 {
		t.Errorf("removed member still sees %v", got)
	}
}

func TestUpdateProject(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	admin, manager, member := app.adminToken("acme"), app.login("project_manager@acme.test").Token, app.login("team_member@acme.test").Token
	app.addPerson("pm2@acme.test", domain.RoleProjectManager, app.acme)
	pm2ID := app.userID("pm2@acme.test")
	pm2 := app.login("pm2@acme.test").Token
	globexAdmin := app.adminToken("globex")

	created := app.createProject(manager, nil)
	path := app.projectPath(created.ID)
	expectStatus(t, app.send("POST", path+"/members", manager, map[string]any{"userId": app.userID("team_member@acme.test").String()}), http.StatusNoContent)

	// The manager edits the project. Leaving out the end date clears it.
	response := app.send("PUT", path, manager, projectBody(map[string]any{"name": "Renamed", "status": "on_hold", "endDate": ""}))
	expectStatus(t, response, http.StatusOK)
	if got := decode[dto.ProjectDetailResponse](t, response); got.Name != "Renamed" || got.Status != domain.ProjectOnHold || got.EndDate != nil || got.Manager.ID != app.userID("project_manager@acme.test") {
		t.Errorf("unexpected project: %+v", got)
	}
	entry := app.client.AuditLog.Query().Where(auditlog.Action("project.updated")).OnlyX(ctx)
	if change, ok := entry.Details["status"].(map[string]any); !ok || change["from"] != "active" || change["to"] != "on_hold" {
		t.Errorf("details = %v", entry.Details)
	}

	// A member can see the project, but is not allowed to change it.
	expectStatus(t, app.send("PUT", path, member, projectBody(nil)), http.StatusForbidden)
	// A Project Manager who has nothing to do with it cannot even see it.
	expectStatus(t, app.send("PUT", path, pm2, projectBody(nil)), http.StatusNotFound)
	// Another organization cannot touch it, and nothing changes.
	expectStatus(t, app.send("PUT", path, globexAdmin, projectBody(map[string]any{"name": "Hacked"})), http.StatusNotFound)
	if app.client.Project.GetX(ctx, created.ID).Name != "Renamed" {
		t.Error("another organization changed the project")
	}

	// Only the administrator can give a project another manager.
	other := map[string]any{"managerId": pm2ID.String()}
	expectStatus(t, app.send("PUT", path, manager, projectBody(other)), http.StatusForbidden)
	expectStatus(t, app.send("POST", path+"/members", manager, map[string]any{"userId": pm2ID.String()}), http.StatusNoContent)
	reassigned := app.send("PUT", path, admin, projectBody(other))
	expectStatus(t, reassigned, http.StatusOK)

	// The new manager is not listed as a member as well, and the old manager lost the project.
	got := decode[dto.ProjectDetailResponse](t, reassigned)
	if got.Manager.ID != pm2ID {
		t.Errorf("manager = %v", got.Manager.ID)
	}
	for _, person := range got.Members {
		if person.ID == pm2ID {
			t.Error("the manager is also listed as a member")
		}
	}
	expectStatus(t, app.do("GET", path, manager, ""), http.StatusNotFound)
	expectStatus(t, app.send("PUT", path, pm2, projectBody(map[string]any{"name": "By the new manager"})), http.StatusOK)

	// Invalid input is refused and nothing changes.
	expectStatus(t, app.send("PUT", path, admin, projectBody(map[string]any{"endDate": "2020-01-01"})), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("PUT", path, admin, projectBody(map[string]any{"managerId": app.userID("team_member@acme.test").String()})), http.StatusUnprocessableEntity)
	if app.client.Project.GetX(ctx, created.ID).Name != "By the new manager" {
		t.Error("a refused update changed the project")
	}
}

func TestDeleteProject(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	admin, manager, member := app.adminToken("acme"), app.login("project_manager@acme.test").Token, app.login("team_member@acme.test").Token
	globexAdmin := app.adminToken("globex")

	created := app.createProject(manager, nil)
	path := app.projectPath(created.ID)
	creatorID := app.userID("project_manager@acme.test")
	taskRow := app.client.Task.Create().SetTenantID(app.acme.ID).SetProjectID(created.ID).SetTitle("A task").SetCreatedByID(creatorID).SaveX(ctx)
	app.client.Comment.Create().SetTenantID(app.acme.ID).SetTaskID(taskRow.ID).SetAuthorID(creatorID).SetBody("Hello").ExecX(ctx)

	// By default, a Project Manager may not delete, even their own project.
	expectStatus(t, app.do("DELETE", path, manager, ""), http.StatusForbidden)
	expectStatus(t, app.do("DELETE", path, member, ""), http.StatusNotFound) // cannot even see it
	expectStatus(t, app.do("DELETE", path, globexAdmin, ""), http.StatusNotFound)
	if !app.client.Project.Query().Where(project.ID(created.ID)).ExistX(ctx) {
		t.Fatal("a refused request deleted the project")
	}

	// With the permission, the manager may delete. The tasks and comments go with it.
	app.setPermissions(admin, "project_manager", []string{"project.delete"})
	expectStatus(t, app.do("DELETE", path, manager, ""), http.StatusNoContent)
	if app.client.Task.Query().Where(task.ProjectID(created.ID)).ExistX(ctx) || app.client.Comment.Query().ExistX(ctx) {
		t.Error("the tasks or comments of the project remain")
	}
	expectStatus(t, app.do("DELETE", path, admin, ""), http.StatusNotFound)

	entry := app.client.AuditLog.Query().Where(auditlog.Action("project.deleted")).OnlyX(ctx)
	if entry.Details["name"] != "Customer Portal" || *entry.TenantID != app.acme.ID {
		t.Errorf("unexpected history entry: %+v", entry)
	}
}

func TestProjectMembers(t *testing.T) {
	app := newTestApp(t)
	admin, manager, member := app.adminToken("acme"), app.login("project_manager@acme.test").Token, app.login("team_member@acme.test").Token
	memberID := app.userID("team_member@acme.test")
	managerID := app.userID("project_manager@acme.test")
	app.addPerson("pm2@acme.test", domain.RoleProjectManager, app.acme)
	pm2 := app.login("pm2@acme.test").Token
	globexMember := app.userID("team_member@globex.test")

	created := app.createProject(manager, nil)
	path := app.projectPath(created.ID)
	add := func(token string, userID any) int {
		return app.send("POST", path+"/members", token, map[string]any{"userId": userID}).Code
	}

	if code := add(manager, memberID.String()); code != http.StatusNoContent {
		t.Fatalf("status = %d", code)
	}
	detail := decode[dto.ProjectDetailResponse](t, app.do("GET", path, manager, ""))
	if len(detail.Members) != 1 || detail.Members[0].ID != memberID || detail.MemberCount != 1 {
		t.Errorf("members = %+v", detail)
	}

	for name, attempt := range map[string]struct {
		got  int
		want int
	}{
		"adding somebody twice":          {add(manager, memberID.String()), http.StatusConflict},
		"adding the manager":             {add(manager, managerID.String()), http.StatusConflict},
		"a user of another organization": {add(manager, globexMember.String()), http.StatusNotFound},
		"a user that does not exist":     {add(manager, uuid.NewString()), http.StatusNotFound},
		"something that is not an ID":    {add(manager, "everyone"), http.StatusUnprocessableEntity},
		"a member adding members":        {add(member, app.userID("org_admin@acme.test").String()), http.StatusForbidden},
		"a stranger adding members":      {add(pm2, memberID.String()), http.StatusNotFound},
		"the administrator adding":       {add(admin, app.userID("org_admin@acme.test").String()), http.StatusNoContent},
	} {
		if attempt.got != attempt.want {
			t.Errorf("%s: status = %d, want %d", name, attempt.got, attempt.want)
		}
	}

	// Inactive people cannot join.
	app.client.User.UpdateOneID(app.userID("pm2@acme.test")).SetStatus(domain.AccountInactive).ExecX(context.Background())
	if code := add(manager, app.userID("pm2@acme.test").String()); code != http.StatusUnprocessableEntity {
		t.Errorf("inactive user: status = %d, want 422", code)
	}

	// Removing. A person who is not a member, or a stranger, cannot be removed.
	remove := func(token string, userID uuid.UUID) int {
		return app.do("DELETE", path+"/members/"+userID.String(), token, "").Code
	}
	if code := remove(member, memberID); code != http.StatusForbidden {
		t.Errorf("a member removing themselves: status = %d, want 403", code)
	}
	if code := remove(manager, memberID); code != http.StatusNoContent {
		t.Errorf("remove: status = %d", code)
	}
	if code := remove(manager, memberID); code != http.StatusNotFound {
		t.Errorf("remove again: status = %d, want 404", code)
	}
	expectStatus(t, app.do("DELETE", path+"/members/not-an-id", manager, ""), http.StatusNotFound)
}

func TestListProjects(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	admin := app.adminToken("acme")
	creatorID := app.userID("org_admin@acme.test")

	alpha := app.createProject(admin, map[string]any{"name": "Alpha", "priority": "low", "status": "planning", "startDate": "2026-03-01"})
	app.createProject(admin, map[string]any{"name": "Bravo", "priority": "urgent", "status": "active", "description": "Warehouse scanners", "startDate": "2026-01-01"})
	app.createProject(admin, map[string]any{"name": "Charlie", "priority": "medium", "status": "completed", "startDate": "2026-02-01"})

	// Two tasks in Alpha, one of them done, and one member.
	app.client.Task.Create().SetTenantID(app.acme.ID).SetProjectID(alpha.ID).SetTitle("One").SetCreatedByID(creatorID).ExecX(ctx)
	app.client.Task.Create().SetTenantID(app.acme.ID).SetProjectID(alpha.ID).SetTitle("Two").SetCreatedByID(creatorID).
		SetStatus(domain.TaskDone).SetCompletedAt(time.Now()).ExecX(ctx)
	expectStatus(t, app.send("POST", app.projectPath(alpha.ID)+"/members", admin, map[string]any{"userId": app.userID("team_member@acme.test").String()}), http.StatusNoContent)

	list := func(query string) dto.ProjectPage {
		response := app.do("GET", "/api/v1/projects"+query, admin, "")
		expectStatus(t, response, http.StatusOK)
		return decode[dto.ProjectPage](t, response)
	}
	order := func(query string) string {
		var names []string
		for _, item := range list(query).Items {
			names = append(names, item.Name)
		}
		return strings.Join(names, ",")
	}

	// The numbers next to a project.
	for _, item := range list("?search=alpha").Items {
		if item.TaskCount != 2 || item.DoneCount != 1 || item.MemberCount != 1 {
			t.Errorf("counts = %+v", item)
		}
	}

	// Sorting by importance and by stage, not alphabetically.
	if got := order("?sort=priority&direction=desc"); got != "Bravo,Charlie,Alpha" {
		t.Errorf("by priority, descending: %s", got)
	}
	if got := order("?sort=priority&direction=asc"); got != "Alpha,Charlie,Bravo" {
		t.Errorf("by priority, ascending: %s", got)
	}
	if got := order("?sort=status&direction=asc"); got != "Alpha,Bravo,Charlie" {
		t.Errorf("by status: %s", got)
	}
	if got := order("?sort=startDate&direction=asc"); got != "Bravo,Charlie,Alpha" {
		t.Errorf("by start date: %s", got)
	}
	if got := order("?sort=name&direction=desc"); got != "Charlie,Bravo,Alpha" {
		t.Errorf("by name: %s", got)
	}

	// Search, filters and paging.
	if got := order("?search=SCANNERS"); got != "Bravo" {
		t.Errorf("search in the description: %s", got)
	}
	if got := order("?status=completed"); got != "Charlie" {
		t.Errorf("status filter: %s", got)
	}
	if got := order("?priority=low"); got != "Alpha" {
		t.Errorf("priority filter: %s", got)
	}
	if got := list("?page=2&pageSize=2&sort=name&direction=asc"); got.Total != 3 || len(got.Items) != 1 || got.Items[0].Name != "Charlie" {
		t.Errorf("paging: %+v", got)
	}
	for _, query := range []string{"?sort=manager_id", "?sort=name%3BDROP%20TABLE%20projects", "?status=done", "?priority=huge", "?pageSize=500", "?page=0"} {
		if code := app.do("GET", "/api/v1/projects"+query, admin, "").Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", query, code)
		}
	}
}

func TestPeopleDirectory(t *testing.T) {
	app := newTestApp(t)
	member := app.login("team_member@acme.test").Token // any member of the organization may ask
	app.client.User.UpdateOneID(app.userID("project_manager@acme.test")).SetStatus(domain.AccountInactive).ExecX(context.Background())

	response := app.do("GET", "/api/v1/people", member, "")
	expectStatus(t, response, http.StatusOK)
	people := decode[[]dto.PersonResponse](t, response)
	if len(people) != 2 { // the inactive manager is not offered
		t.Errorf("people = %+v", people)
	}
	for _, person := range people {
		if strings.Contains(person.FullName, "globex") {
			t.Errorf("a person of another organization is listed: %+v", person)
		}
	}
	// A picker needs names and roles. Contact details stay private.
	body := strings.ToLower(response.Body.String())
	if strings.Contains(body, "email") || strings.Contains(body, "@acme.test") || strings.Contains(body, "phone") || strings.Contains(body, "hash") {
		t.Errorf("the directory shows private details: %s", response.Body)
	}

	if got := decode[[]dto.PersonResponse](t, app.do("GET", "/api/v1/people?role=org_admin", member, "")); len(got) != 1 || got[0].Role != domain.RoleOrgAdmin {
		t.Errorf("role filter: %+v", got)
	}
	if got := decode[[]dto.PersonResponse](t, app.do("GET", "/api/v1/people?search=nobody-has-this-name", member, "")); got == nil || len(got) != 0 {
		t.Errorf("an empty search must give an empty list: %+v", got)
	}
	expectStatus(t, app.do("GET", "/api/v1/people?role=super_admin", member, ""), http.StatusUnprocessableEntity)
}
