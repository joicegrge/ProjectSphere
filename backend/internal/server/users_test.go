package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
)

// httpResult wraps a recorded response, so that helper functions can return it.
type httpResult struct{ *httptest.ResponseRecorder }

// userID returns the ID of the user with this email.
func (a *testApp) userID(email string) uuid.UUID {
	return a.client.User.Query().Where(user.Email(email)).OnlyX(context.Background()).ID
}

// adminToken signs in as the administrator of an organization ("acme" or "globex").
func (a *testApp) adminToken(code string) string { return a.login("org_admin@" + code + ".test").Token }

// newUserBody is a valid "add user" request that tests change one field of.
func newUserBody(overrides map[string]any) map[string]any {
	body := map[string]any{
		"fullName": "Nina New", "email": "nina@acme.test", "role": "team_member",
		"jobTitle": "Designer", "phone": "+1 555 0101", "password": "Strong-Pass-1",
	}
	for key, value := range overrides {
		body[key] = value
	}
	return body
}

func TestOrganizationAdminAreaIsOnlyForTheOrganizationAdmin(t *testing.T) {
	app := newTestApp(t)
	someone := app.userID("team_member@acme.test").String()

	endpoints := []struct {
		method, path string
		body         any
	}{
		{"PUT", "/api/v1/organization", map[string]any{"name": "X", "contactName": "Y", "contactEmail": "y@x.test"}},
		{"GET", "/api/v1/users", nil},
		{"POST", "/api/v1/users", newUserBody(nil)},
		{"PUT", "/api/v1/users/" + someone, map[string]any{"fullName": "X", "email": "x@x.test", "role": "org_admin"}},
		{"PATCH", "/api/v1/users/" + someone + "/status", map[string]any{"status": "inactive"}},
		{"POST", "/api/v1/users/" + someone + "/password", map[string]any{"password": "Strong-Pass-1"}},
		{"GET", "/api/v1/permissions", nil},
		{"PUT", "/api/v1/permissions/team_member", map[string]any{"permissions": []string{"audit.view"}}},
	}

	// A team member must not be able to make themselves an administrator.
	for _, email := range []string{"project_manager@acme.test", "team_member@acme.test", "root@platform.test"} {
		token := app.login(email).Token
		for _, endpoint := range endpoints {
			if response := app.send(endpoint.method, endpoint.path, token, endpoint.body); response.Code != http.StatusForbidden {
				t.Errorf("%s %s %s: status = %d, want 403", email, endpoint.method, endpoint.path, response.Code)
			}
		}
	}
	for _, endpoint := range endpoints {
		if response := app.send(endpoint.method, endpoint.path, "", endpoint.body); response.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: status = %d, want 401", endpoint.method, endpoint.path, response.Code)
		}
	}

	// Nothing may have changed.
	ctx := context.Background()
	member := app.client.User.GetX(ctx, app.userID("team_member@acme.test"))
	if member.Role != domain.RoleTeamMember || member.Status != domain.AccountActive || app.client.User.Query().CountX(ctx) != 7 {
		t.Errorf("data was changed by a forbidden request: %+v", member)
	}
}

func TestListUsers(t *testing.T) {
	app := newTestApp(t)
	token := app.adminToken("acme")
	list := func(query string) dto.UserPage {
		response := app.do("GET", "/api/v1/users"+query, token, "")
		expectStatus(t, response, http.StatusOK)
		return decode[dto.UserPage](t, response)
	}

	all := list("?sort=email&direction=asc")
	if all.Total != 3 || all.Items[0].Email != "org_admin@acme.test" {
		t.Errorf("list = %+v", all)
	}
	for _, item := range all.Items {
		if strings.HasSuffix(item.Email, "@globex.test") {
			t.Errorf("a user of another organization is listed: %s", item.Email)
		}
	}
	if got := list("?role=team_member"); got.Total != 1 || got.Items[0].Role != domain.RoleTeamMember {
		t.Errorf("role filter: %+v", got)
	}
	if got := list("?search=PROJECT_MAN"); got.Total != 1 {
		t.Errorf("search: %+v", got)
	}
	// Even a search for another organization's address finds nothing.
	if got := list("?search=globex"); got.Total != 0 {
		t.Errorf("search found %d users of another organization", got.Total)
	}
	if got := list("?page=2&pageSize=2&sort=name&direction=asc"); got.Total != 3 || len(got.Items) != 1 {
		t.Errorf("paging: %+v", got)
	}

	app.client.User.UpdateOneID(app.userID("team_member@acme.test")).SetStatus(domain.AccountInactive).ExecX(context.Background())
	if got := list("?status=inactive"); got.Total != 1 {
		t.Errorf("status filter: %+v", got)
	}

	// The password hash is never part of the answer.
	if strings.Contains(strings.ToLower(app.do("GET", "/api/v1/users", token, "").Body.String()), "hash") {
		t.Error("the list contains the password hash")
	}
	for _, query := range []string{"?sort=password_hash", "?role=super_admin", "?status=deleted", "?pageSize=1000", "?page=0"} {
		if response := app.do("GET", "/api/v1/users"+query, token, ""); response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", query, response.Code)
		}
	}
}

func TestCreateUser(t *testing.T) {
	app := newTestApp(t)
	token := app.adminToken("acme")
	ctx := context.Background()

	// The request names the other organization twice. It has no effect.
	body := newUserBody(map[string]any{
		"email": "Nina@Acme.TEST", "tenantId": app.globex.ID, "tenant_id": app.globex.ID,
	})
	response := app.send("POST", "/api/v1/users", token, body)
	expectStatus(t, response, http.StatusCreated)
	created := decode[dto.AdminUserResponse](t, response)
	if created.Email != "nina@acme.test" || created.Role != domain.RoleTeamMember || created.Status != domain.AccountActive {
		t.Errorf("unexpected user: %+v", created)
	}
	if *app.client.User.GetX(ctx, created.ID).TenantID != app.acme.ID {
		t.Error("the user was created in another organization")
	}
	if created.JobTitle != "Designer" || created.Phone != "+1 555 0101" {
		t.Errorf("optional details were lost: %+v", created)
	}

	// The new user can sign in at once, with the permissions of the role.
	login := app.tryLogin("nina@acme.test", "Strong-Pass-1")
	expectStatus(t, login, http.StatusOK)
	if got := decode[dto.LoginResponse](t, login).User; got.Organization.ID != app.acme.ID || len(got.Permissions) == 0 {
		t.Errorf("unexpected profile: %+v", got)
	}

	entry := app.client.AuditLog.Query().Where(auditlog.Action("user.created")).OnlyX(ctx)
	if *entry.TenantID != app.acme.ID || *entry.EntityID != created.ID || strings.Contains(entry.String(), "Strong-Pass-1") {
		t.Errorf("unexpected history entry: %+v", entry)
	}
}

func TestCreateUserRejectsBadInput(t *testing.T) {
	app := newTestApp(t)
	token := app.adminToken("acme")

	tests := []struct {
		name       string
		overrides  map[string]any
		wantStatus int
		wantField  string
	}{
		{"blank name", map[string]any{"fullName": "  "}, http.StatusUnprocessableEntity, "fullName"},
		{"bad email", map[string]any{"email": "nope"}, http.StatusUnprocessableEntity, "email"},
		{"super admin role", map[string]any{"role": "super_admin"}, http.StatusUnprocessableEntity, "role"},
		{"made-up role", map[string]any{"role": "owner"}, http.StatusUnprocessableEntity, "role"},
		{"weak password", map[string]any{"password": "abc"}, http.StatusUnprocessableEntity, "password"},
		{"email of a colleague", map[string]any{"email": "team_member@acme.test"}, http.StatusConflict, "email"},
		{"email with other capitals", map[string]any{"email": "TEAM_MEMBER@ACME.TEST"}, http.StatusConflict, "email"},
		// Emails are unique on the whole platform, so this must not be possible either.
		{"email of another organization", map[string]any{"email": "team_member@globex.test"}, http.StatusConflict, "email"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := app.send("POST", "/api/v1/users", token, newUserBody(tt.overrides))
			expectStatus(t, response, tt.wantStatus)
			if decode[dto.ErrorResponse](t, response).Error.Fields[tt.wantField] == "" {
				t.Errorf("no message for %q: %s", tt.wantField, response.Body)
			}
		})
	}
	if n := app.client.User.Query().CountX(context.Background()); n != 7 {
		t.Errorf("users = %d, want 7: a failed request created a user", n)
	}
}

// TestUsersOfOtherOrganizationsCannotBeReachedOrChanged is the heart of tenant isolation
// for user management: the administrator of Acme uses the real ID of a Globex user.
func TestUsersOfOtherOrganizationsCannotBeReachedOrChanged(t *testing.T) {
	app := newTestApp(t)
	acmeAdmin := app.adminToken("acme")
	victim := app.userID("team_member@globex.test").String()
	ctx := context.Background()

	attacks := []struct {
		method, path string
		body         any
	}{
		{"PUT", "/api/v1/users/" + victim, map[string]any{"fullName": "Hacked", "email": "hacked@acme.test", "role": "org_admin"}},
		{"PATCH", "/api/v1/users/" + victim + "/status", map[string]any{"status": "inactive"}},
		{"POST", "/api/v1/users/" + victim + "/password", map[string]any{"password": "Hacked-Pass-1"}},
		{"PUT", "/api/v1/users/not-an-id", map[string]any{"fullName": "X", "email": "x@x.test", "role": "team_member"}},
	}
	for _, attack := range attacks {
		// 404, the same answer as for a user that does not exist, so that nobody can
		// find out which users exist in other organizations.
		if response := app.send(attack.method, attack.path, acmeAdmin, attack.body); response.Code != http.StatusNotFound {
			t.Errorf("%s %s: status = %d, want 404", attack.method, attack.path, response.Code)
		}
	}
	if response := app.send("PUT", "/api/v1/users/"+uuid.NewString(), acmeAdmin,
		map[string]any{"fullName": "X", "email": "x@x.test", "role": "team_member"}); response.Code != http.StatusNotFound {
		t.Errorf("unknown user: status = %d, want 404", response.Code)
	}

	// The victim is exactly as before, and can still sign in with the old password.
	unchanged := app.client.User.GetX(ctx, app.userID("team_member@globex.test"))
	if unchanged.FullName != "Test User" || unchanged.Role != domain.RoleTeamMember || unchanged.Status != domain.AccountActive || unchanged.Email != "team_member@globex.test" {
		t.Errorf("the user of another organization was changed: %+v", unchanged)
	}
	app.login("team_member@globex.test")
}

func TestUpdateUser(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	member := app.userID("team_member@acme.test")
	path := "/api/v1/users/" + member.String()
	body := func(overrides map[string]any) map[string]any {
		base := map[string]any{"fullName": "Maya Member", "email": "team_member@acme.test", "role": "project_manager", "jobTitle": "Lead", "phone": "123"}
		for key, value := range overrides {
			base[key] = value
		}
		return base
	}

	response := app.send("PUT", path, admin, body(nil))
	expectStatus(t, response, http.StatusOK)
	if got := decode[dto.AdminUserResponse](t, response); got.FullName != "Maya Member" || got.Role != domain.RoleProjectManager || got.JobTitle != "Lead" {
		t.Errorf("unexpected user: %+v", got)
	}

	// The role change is recorded with the old and the new value.
	entry := app.client.AuditLog.Query().Where(auditlog.Action("user.updated")).OnlyX(context.Background())
	if change, ok := entry.Details["role"].(map[string]any); !ok || change["from"] != "team_member" || change["to"] != "project_manager" {
		t.Errorf("details = %v", entry.Details)
	}

	// An email that somebody else uses is refused. The user's own email is fine.
	expectStatus(t, app.send("PUT", path, admin, body(map[string]any{"email": "project_manager@acme.test"})), http.StatusConflict)
	expectStatus(t, app.send("PUT", path, admin, body(map[string]any{"email": "team_member@globex.test"})), http.StatusConflict)
	expectStatus(t, app.send("PUT", path, admin, body(map[string]any{"role": "super_admin"})), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("PUT", path, admin, body(map[string]any{"fullName": ""})), http.StatusUnprocessableEntity)

	// Changing the email moves the login to the new address.
	expectStatus(t, app.send("PUT", path, admin, body(map[string]any{"email": "Maya@Acme.test"})), http.StatusOK)
	expectStatus(t, app.tryLogin("maya@acme.test", testPassword), http.StatusOK)
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusUnauthorized)
}

func TestAdministratorCannotLockTheOrganizationOut(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	self := "/api/v1/users/" + app.userID("org_admin@acme.test").String()

	// Lowering their own role could leave the organization without an administrator.
	response := app.send("PUT", self, admin, map[string]any{"fullName": "Test User", "email": "org_admin@acme.test", "role": "team_member"})
	expectStatus(t, response, http.StatusConflict)
	expectStatus(t, app.send("PATCH", self+"/status", admin, map[string]any{"status": "inactive"}), http.StatusConflict)
	expectStatus(t, app.send("POST", self+"/password", admin, map[string]any{"password": "Strong-Pass-1"}), http.StatusConflict)

	// Changing their own details without changing the role is fine.
	expectStatus(t, app.send("PUT", self, admin, map[string]any{"fullName": "Admin Renamed", "email": "org_admin@acme.test", "role": "org_admin"}), http.StatusOK)

	// Another administrator can change the role, because at least one remains.
	app.send("PUT", "/api/v1/users/"+app.userID("project_manager@acme.test").String(), admin,
		map[string]any{"fullName": "Second Admin", "email": "project_manager@acme.test", "role": "org_admin"})
	second := app.login("project_manager@acme.test").Token
	expectStatus(t, app.send("PUT", self, second, map[string]any{"fullName": "Demoted", "email": "org_admin@acme.test", "role": "team_member"}), http.StatusOK)
	expectStatus(t, app.do("GET", "/api/v1/users", second, ""), http.StatusOK)
}

func TestDeactivatingAUserEndsTheirSessions(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	member := app.login("team_member@acme.test")
	path := "/api/v1/users/" + member.User.ID.String() + "/status"
	ctx := context.Background()

	expectStatus(t, app.send("PATCH", path, admin, map[string]any{"status": "inactive"}), http.StatusOK)
	expectStatus(t, app.do("GET", "/api/v1/auth/me", member.Token, ""), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusForbidden)

	// Reactivating does not bring the old token back, only a new sign-in works.
	expectStatus(t, app.send("PATCH", path, admin, map[string]any{"status": "active"}), http.StatusOK)
	expectStatus(t, app.do("GET", "/api/v1/auth/me", member.Token, ""), http.StatusUnauthorized)
	app.login("team_member@acme.test")

	// Repeating a change is harmless and does not fill the history.
	app.send("PATCH", path, admin, map[string]any{"status": "active"})
	if n := app.client.AuditLog.Query().Where(auditlog.Action("user.activated")).CountX(ctx); n != 1 {
		t.Errorf("activation entries = %d, want 1", n)
	}
	expectStatus(t, app.send("PATCH", path, admin, map[string]any{"status": "paused"}), http.StatusUnprocessableEntity)
}

func TestResetPassword(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	member := app.login("team_member@acme.test")
	path := "/api/v1/users/" + member.User.ID.String() + "/password"

	expectStatus(t, app.send("POST", path, admin, map[string]any{"password": "short"}), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("POST", path, admin, map[string]any{"password": "Brand-New-Pass-9"}), http.StatusNoContent)

	// The old password and the old session stop working. The new password works.
	expectStatus(t, app.do("GET", "/api/v1/auth/me", member.Token, ""), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", "Brand-New-Pass-9"), http.StatusOK)

	// The history says that it happened, but never contains a password.
	entry := app.client.AuditLog.Query().Where(auditlog.Action("user.password_reset")).OnlyX(context.Background())
	if strings.Contains(entry.String(), "Brand-New") || strings.Contains(entry.String(), "$2a$") {
		t.Errorf("the history entry contains secrets: %s", entry)
	}
}

func TestRolePermissions(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	ctx := context.Background()
	set := func(role string, permissions any) int {
		return app.send("PUT", "/api/v1/permissions/"+role, admin, map[string]any{"permissions": permissions}).Code
	}

	view := decode[dto.PermissionsResponse](t, app.do("GET", "/api/v1/permissions", admin, ""))
	if len(view.Available) != len(domain.Permission("").Values()) || len(view.Roles["team_member"]) != len(domain.DefaultPermissions()[domain.RoleTeamMember]) {
		t.Errorf("defaults: %+v", view)
	}
	if _, found := view.Roles["org_admin"]; found {
		t.Error("the role of the administrator must not be configurable")
	}

	// Changing the permissions takes effect at the next sign-in, and only for Acme.
	if code := set("project_manager", []string{"audit.view", "audit.view", "task.create"}); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	got := app.login("project_manager@acme.test").User.Permissions
	if len(got) != 2 || got[0] != "audit.view" || got[1] != "task.create" {
		t.Errorf("permissions of the Acme project manager = %v", got)
	}
	if other := app.login("project_manager@globex.test").User.Permissions; len(other) != len(domain.DefaultPermissions()[domain.RoleProjectManager]) {
		t.Errorf("another organization was affected: %v", other)
	}

	// Taking everything away is allowed. The answer is an empty list, never null.
	response := app.send("PUT", "/api/v1/permissions/team_member", admin, map[string]any{"permissions": []string{}})
	expectStatus(t, response, http.StatusOK)
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Errorf("body = %s", response.Body)
	}
	if got := app.login("team_member@acme.test").User.Permissions; len(got) != 0 {
		t.Errorf("permissions = %v", got)
	}

	// Things that must be refused.
	if code := set("project_manager", []string{"project.destroy_everything"}); code != http.StatusUnprocessableEntity {
		t.Errorf("unknown permission: status = %d", code)
	}
	if code := set("org_admin", []string{"audit.view"}); code != http.StatusNotFound {
		t.Errorf("admin role: status = %d", code)
	}
	if code := set("super_admin", []string{"audit.view"}); code != http.StatusNotFound {
		t.Errorf("super admin role: status = %d", code)
	}
	expectStatus(t, app.send("PUT", "/api/v1/permissions/team_member", admin, map[string]any{}), http.StatusUnprocessableEntity)

	// The history lists what was added and removed.
	if n := app.client.AuditLog.Query().Where(auditlog.Action("permissions.updated"), auditlog.TenantID(app.acme.ID)).CountX(ctx); n != 2 {
		t.Errorf("history entries = %d, want 2", n)
	}
}

func TestOrganizationProfile(t *testing.T) {
	app := newTestApp(t)
	admin := app.adminToken("acme")
	update := map[string]any{
		"name": "Acme Renamed", "contactName": "New Contact", "contactEmail": "Contact@Acme.test",
		"contactPhone": "+1 555 0102", "address": "1 Main Street", "website": "https://acme.example",
		"code": "stolen", // the code cannot be changed, so this is ignored
	}

	response := app.send("PUT", "/api/v1/organization", admin, update)
	expectStatus(t, response, http.StatusOK)
	got := decode[dto.OrganizationResponse](t, response)
	if got.Name != "Acme Renamed" || got.Code != "acme" || got.ContactEmail != "contact@acme.test" || got.Website != "https://acme.example" {
		t.Errorf("unexpected organization: %+v", got)
	}

	// Everybody in the organization can read it. Another organization is not affected.
	member := app.login("team_member@acme.test").Token
	if read := decode[dto.OrganizationResponse](t, app.do("GET", "/api/v1/organization", member, "")); read.Name != "Acme Renamed" {
		t.Errorf("a member sees %q", read.Name)
	}
	if other := app.client.Tenant.GetX(context.Background(), app.globex.ID); other.Name != "globex Ltd" {
		t.Errorf("another organization was changed: %q", other.Name)
	}

	for _, bad := range []map[string]any{
		{"name": " ", "contactName": "X", "contactEmail": "x@x.test"},
		{"name": "X", "contactName": "", "contactEmail": "x@x.test"},
		{"name": "X", "contactName": "X", "contactEmail": "nope"},
		{"name": "X", "contactName": "X", "contactEmail": "x@x.test", "website": "not a web address"},
		{"name": "X", "contactName": "X", "contactEmail": "x@x.test", "address": strings.Repeat("a", 301)},
	} {
		expectStatus(t, app.send("PUT", "/api/v1/organization", admin, bad), http.StatusUnprocessableEntity)
	}
	if n := app.client.AuditLog.Query().Where(auditlog.Action("organization.updated")).CountX(context.Background()); n != 1 {
		t.Errorf("history entries = %d, want 1", n)
	}
}

func TestOwnProfile(t *testing.T) {
	app := newTestApp(t)
	login := app.login("team_member@acme.test")

	// Role and email are in the request, but they are not for the user to change.
	response := app.send("PUT", "/api/v1/auth/me", login.Token, map[string]any{
		"fullName": "Maya Member", "jobTitle": "Tester", "phone": "555", "role": "org_admin", "email": "boss@acme.test",
	})
	expectStatus(t, response, http.StatusOK)
	got := decode[dto.UserResponse](t, response)
	if got.FullName != "Maya Member" || got.JobTitle != "Tester" || got.Role != domain.RoleTeamMember || got.Email != "team_member@acme.test" {
		t.Errorf("unexpected profile: %+v", got)
	}
	expectStatus(t, app.send("PUT", "/api/v1/auth/me", login.Token, map[string]any{"fullName": " "}), http.StatusUnprocessableEntity)

	// The Super Admin has no organization and can edit the profile as well.
	root := app.login("root@platform.test").Token
	expectStatus(t, app.send("PUT", "/api/v1/auth/me", root, map[string]any{"fullName": "Root Renamed"}), http.StatusOK)
}

func TestChangeOwnPassword(t *testing.T) {
	app := newTestApp(t)
	login := app.login("team_member@acme.test")
	change := func(current, next string) *httpResult {
		return &httpResult{app.send("POST", "/api/v1/auth/change-password", login.Token,
			map[string]any{"currentPassword": current, "newPassword": next})}
	}

	expectField := func(result *httpResult, field string) {
		t.Helper()
		expectStatus(t, result.ResponseRecorder, http.StatusUnprocessableEntity)
		if decode[dto.ErrorResponse](t, result.ResponseRecorder).Error.Fields[field] == "" {
			t.Errorf("no message for %q: %s", field, result.Body)
		}
	}
	expectField(change("wrong-password", "Another-Pass-1"), "currentPassword")
	expectField(change(testPassword, "short"), "newPassword")
	expectField(change(testPassword, testPassword), "newPassword")

	expectStatus(t, change(testPassword, "Another-Pass-1").ResponseRecorder, http.StatusNoContent)
	// All sessions end, including the one that made the change.
	expectStatus(t, app.do("GET", "/api/v1/auth/me", login.Token, ""), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", "Another-Pass-1"), http.StatusOK)
}

func TestChangePasswordCannotBeUsedToGuessThePassword(t *testing.T) {
	app := newTestApp(t)
	token := app.login("team_member@acme.test").Token // for example a stolen token
	attempt := func(guess string) int {
		return app.send("POST", "/api/v1/auth/change-password", token,
			map[string]any{"currentPassword": guess, "newPassword": "Another-Pass-1"}).Code
	}

	for range 5 {
		if code := attempt("wrong"); code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", code)
		}
	}
	// The correct password is refused too, so guessing never gets an answer.
	if code := attempt(testPassword); code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", code)
	}
}
