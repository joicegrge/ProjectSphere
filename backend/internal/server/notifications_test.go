package server

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"projectsphere/backend/internal/dto"
)

func (a *testApp) notifications(token, query string) dto.NotificationListResponse {
	a.t.Helper()
	response := a.do("GET", "/api/v1/notifications"+query, token, "")
	expectStatus(a.t, response, http.StatusOK)
	return decode[dto.NotificationListResponse](a.t, response)
}

func notificationTypes(list dto.NotificationListResponse) []string {
	var out []string
	for _, item := range list.Items {
		out = append(out, item.Type)
	}
	return out
}

func TestNotificationEndpointsAreOnlyForMembersOfAnOrganization(t *testing.T) {
	app := newTestApp(t)
	root := app.login("root@platform.test").Token
	id := uuid.NewString()
	for _, e := range []struct{ method, path string }{
		{"GET", "/api/v1/notifications"}, {"GET", "/api/v1/notifications/unread-count"},
		{"POST", "/api/v1/notifications/read-all"}, {"POST", "/api/v1/notifications/" + id + "/read"},
		{"GET", "/api/v1/audit-logs"},
	} {
		expectStatus(t, app.do(e.method, e.path, "", ""), http.StatusUnauthorized)
	}
	// The Super Admin has own alerts, but still no access to an organization's history.
	expectStatus(t, app.do("GET", "/api/v1/notifications", root, ""), http.StatusOK)
	expectStatus(t, app.do("GET", "/api/v1/audit-logs", root, ""), http.StatusForbidden)
}

func TestAlertsAreSentToTheRightPeople(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)

	// Being added to a project: the new member is told, the manager who did it is not.
	// (The fixture added the member already.)
	if got := notificationTypes(app.notifications(f.member, "")); len(got) != 1 || got[0] != "project.member_added" {
		t.Fatalf("member alerts = %v", got)
	}
	if list := app.notifications(f.manager, ""); list.Total != 0 || list.Unread != 0 {
		t.Errorf("the manager was told about their own action: %+v", list)
	}

	// A task given to somebody tells that person only.
	task := app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String()})
	if got := notificationTypes(app.notifications(f.member, "")); len(got) != 2 || got[0] != "task.assigned" {
		t.Errorf("member alerts = %v", got)
	}
	if app.notifications(f.manager, "").Total != 0 || app.notifications(f.outsider, "").Total != 0 {
		t.Error("somebody else was told")
	}

	// Saving the task again, with the same assignee, tells nobody new.
	update := taskBody(f.project.ID, map[string]any{"assigneeId": f.memberID.String(), "title": "New title"})
	delete(update, "projectId")
	expectStatus(t, app.send("PUT", app.taskPath(task.ID), f.manager, update), http.StatusOK)
	if app.notifications(f.member, "").Total != 2 {
		t.Error("an unchanged assignee was told again")
	}

	// The assignee changes the status: the creator is told, the assignee is not.
	expectStatus(t, app.send("PATCH", app.taskPath(task.ID)+"/status", f.member, map[string]any{"status": "done"}), http.StatusOK)
	if got := notificationTypes(app.notifications(f.manager, "")); len(got) != 1 || got[0] != "task.status_changed" {
		t.Errorf("manager alerts = %v", got)
	}

	// A comment by the assignee tells the creator. A comment by the creator tells the assignee.
	expectStatus(t, app.send("POST", app.taskPath(task.ID)+"/comments", f.member, map[string]any{"body": "Done"}), http.StatusCreated)
	expectStatus(t, app.send("POST", app.taskPath(task.ID)+"/comments", f.manager, map[string]any{"body": "Thanks"}), http.StatusCreated)
	if app.notifications(f.manager, "").Total != 2 || app.notifications(f.member, "").Total != 3 {
		t.Errorf("after comments: manager %d, member %d", app.notifications(f.manager, "").Total, app.notifications(f.member, "").Total)
	}
}

func TestSupportRequestAlertsTheAdministrators(t *testing.T) {
	app := newTestApp(t)
	superAdmin := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token
	globexAdmin := app.login("org_admin@globex.test").Token

	grant := app.supportRequest(superAdmin, app.acme.ID)

	list := app.notifications(acmeAdmin, "")
	if got := notificationTypes(list); len(got) != 1 || got[0] != "support.requested" || list.Unread != 1 {
		t.Fatalf("administrator alerts = %v, unread %d", got, list.Unread)
	}
	if item := list.Items[0]; item.EntityType != "support_access" || item.EntityID == nil || *item.EntityID != grant.ID {
		t.Errorf("the alert does not point at the request: %+v", item)
	}
	// Another organization is not told.
	if app.notifications(globexAdmin, "").Total != 0 {
		t.Error("another organization was told")
	}
}

func TestTheSuperAdminIsToldWhatTheOrganizationDecided(t *testing.T) {
	app := newTestApp(t)
	superAdmin := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token

	grant := app.supportRequest(superAdmin, app.acme.ID)
	if app.notifications(superAdmin, "").Total != 0 {
		t.Error("the Super Admin was told about their own request")
	}
	decide := "/api/v1/support-access/" + grant.ID.String()
	expectStatus(t, app.send("POST", decide+"/approve", acmeAdmin, map[string]any{"hours": 1}), http.StatusNoContent)
	expectStatus(t, app.do("POST", decide+"/revoke", acmeAdmin, ""), http.StatusNoContent)

	list := app.notifications(superAdmin, "")
	got := notificationTypes(list)
	if len(got) != 2 || got[0] != "support.revoked" || got[1] != "support.approved" || list.Unread != 2 {
		t.Fatalf("Super Admin alerts = %v, unread %d", got, list.Unread)
	}
	// The administrator cannot read or change an alert of the Super Admin.
	read := "/api/v1/notifications/" + list.Items[0].ID.String() + "/read"
	expectStatus(t, app.do("POST", read, acmeAdmin, ""), http.StatusNotFound)
	expectStatus(t, app.do("POST", read, superAdmin, ""), http.StatusNoContent)
	if app.notifications(superAdmin, "").Unread != 1 {
		t.Error("the alert was not marked as read")
	}
}

func TestReadingNotifications(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	app.createTask(f.manager, f.project.ID, map[string]any{"assigneeId": f.memberID.String()})

	list := app.notifications(f.member, "")
	if list.Total != 2 || list.Unread != 2 {
		t.Fatalf("list = %+v", list)
	}
	count := decode[dto.UnreadCountResponse](t, app.do("GET", "/api/v1/notifications/unread-count", f.member, ""))
	if count.Unread != 2 {
		t.Errorf("unread = %d", count.Unread)
	}

	// Nobody else can touch the alert: it answers as if it did not exist.
	one := "/api/v1/notifications/" + list.Items[0].ID.String() + "/read"
	expectStatus(t, app.do("POST", one, f.manager, ""), http.StatusNotFound)
	expectStatus(t, app.do("POST", one, app.login("org_admin@globex.test").Token, ""), http.StatusNotFound)
	if app.notifications(f.member, "").Unread != 2 {
		t.Error("a stranger marked an alert as read")
	}

	expectStatus(t, app.do("POST", one, f.member, ""), http.StatusNoContent)
	expectStatus(t, app.do("POST", one, f.member, ""), http.StatusNoContent) // again is harmless
	if got := app.notifications(f.member, "?unread=true"); got.Total != 1 || got.Unread != 1 {
		t.Errorf("unread list = %+v", got)
	}

	expectStatus(t, app.do("POST", "/api/v1/notifications/read-all", f.member, ""), http.StatusNoContent)
	if app.notifications(f.member, "").Unread != 0 {
		t.Error("read-all left unread alerts")
	}
}

func TestAuditLog(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	admin := app.adminToken("acme")
	app.createTask(f.manager, f.project.ID, nil)

	response := app.do("GET", "/api/v1/audit-logs?category=tasks", admin, "")
	expectStatus(t, response, http.StatusOK)
	page := decode[dto.AuditPage](t, response)
	if page.Total != 1 || page.Items[0].Action != "task.created" || page.Items[0].Actor == "" {
		t.Errorf("tasks history = %+v", page.Items)
	}
	all := decode[dto.AuditPage](t, app.do("GET", "/api/v1/audit-logs", admin, ""))
	if all.Total < 3 {
		t.Errorf("history has only %d entries", all.Total)
	}

	// Filter by person.
	byManager := decode[dto.AuditPage](t, app.do("GET", "/api/v1/audit-logs?actorId="+f.managerID.String(), admin, ""))
	for _, entry := range byManager.Items {
		if entry.Actor != "Test User" || entry.Action == "" {
			t.Errorf("entry = %+v", entry)
		}
	}

	// Bad filters are refused, and a search text cannot be smuggled in.
	expectStatus(t, app.do("GET", "/api/v1/audit-logs?category=task.", admin, ""), http.StatusUnprocessableEntity)
	expectStatus(t, app.do("GET", "/api/v1/audit-logs?actorId=abc", admin, ""), http.StatusUnprocessableEntity)

	// Only people with the permission see the history.
	expectStatus(t, app.do("GET", "/api/v1/audit-logs", f.manager, ""), http.StatusForbidden)
	expectStatus(t, app.do("GET", "/api/v1/audit-logs", f.member, ""), http.StatusForbidden)

	// Another organization sees only its own history.
	other := decode[dto.AuditPage](t, app.do("GET", "/api/v1/audit-logs", app.adminToken("globex"), ""))
	for _, entry := range other.Items {
		if entry.Action == "task.created" {
			t.Error("the history of another organization leaked")
		}
	}
}
