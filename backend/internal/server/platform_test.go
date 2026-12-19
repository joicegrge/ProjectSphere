package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
)

// send converts a Go value to JSON and sends it. It returns the raw response.
func (a *testApp) send(method, path, token string, body any) *httptest.ResponseRecorder {
	payload, err := json.Marshal(body)
	if err != nil {
		a.t.Fatal(err)
	}
	return a.do(method, path, token, string(payload))
}

// registrationBody is a valid request that tests change one field of.
func registrationBody(overrides map[string]any) map[string]any {
	body := map[string]any{
		"name": "Initech", "code": "initech", "contactPhone": "+1 555 0100",
		"adminName": "Bill Lumbergh", "adminEmail": "bill@initech.test",
		"adminPassword": "Strong-Pass-1",
	}
	for key, value := range overrides {
		body[key] = value
	}
	return body
}

// firstSuperAdmin signs in as the Super Admin that newTestApp created.
func (a *testApp) firstSuperAdmin() string { return a.login("root@platform.test").Token }

func TestPlatformEndpointsAreOnlyForTheSuperAdmin(t *testing.T) {
	app := newTestApp(t)
	someID := uuid.NewString()

	// Every platform endpoint, with a body that would be valid.
	endpoints := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/v1/platform/tenants", nil},
		{"POST", "/api/v1/platform/tenants", registrationBody(nil)},
		{"PATCH", "/api/v1/platform/tenants/" + someID + "/status", map[string]any{"status": "inactive"}},
		{"GET", "/api/v1/platform/settings", nil},
		{"PUT", "/api/v1/platform/settings", map[string]any{"supportEmail": "a@b.test", "maxUploadMb": 5, "sessionHours": 8}},
		{"GET", "/api/v1/platform/activity", nil},
		{"GET", "/api/v1/platform/support-access", nil},
		{"POST", "/api/v1/platform/support-access", map[string]any{"organizationId": app.acme.ID, "reason": "Help"}},
		{"POST", "/api/v1/platform/support-access/" + someID + "/end", nil},
		{"GET", "/api/v1/platform/support-access/" + someID + "/workspace", nil},
	}

	for _, role := range []string{"org_admin", "project_manager", "team_member"} {
		token := app.login(role + "@acme.test").Token
		for _, endpoint := range endpoints {
			response := app.send(endpoint.method, endpoint.path, token, endpoint.body)
			if response.Code != http.StatusForbidden {
				t.Errorf("%s %s %s: status = %d, want 403", role, endpoint.method, endpoint.path, response.Code)
			}
		}
	}
	for _, endpoint := range endpoints {
		if response := app.send(endpoint.method, endpoint.path, "", endpoint.body); response.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: status = %d, want 401", endpoint.method, endpoint.path, response.Code)
		}
	}

	// Nothing above may have changed any data.
	if n := app.client.Tenant.Query().CountX(context.Background()); n != 2 {
		t.Errorf("organizations = %d, want 2", n)
	}
}

func TestListOrganizations(t *testing.T) {
	app := newTestApp(t)
	token := app.firstSuperAdmin()
	list := func(query string) dto.PageResponse[dto.TenantResponse] {
		response := app.do("GET", "/api/v1/platform/tenants"+query, token, "")
		expectStatus(t, response, http.StatusOK)
		return decode[dto.PageResponse[dto.TenantResponse]](t, response)
	}
	names := func(page dto.PageResponse[dto.TenantResponse]) []string {
		var out []string
		for _, item := range page.Items {
			out = append(out, item.Code)
		}
		return out
	}

	all := list("")
	if all.Total != 2 || all.Page != 1 || all.PageSize != 10 {
		t.Errorf("defaults: %+v", all)
	}
	if got := names(list("?sort=name&direction=desc")); got[0] != "globex" {
		t.Errorf("descending order = %v", got)
	}
	if got := list("?search=GLOB"); got.Total != 1 || got.Items[0].Code != "globex" {
		t.Errorf("search is not case-insensitive: %+v", got)
	}
	if got := list("?search=contact@acme"); got.Total != 1 {
		t.Errorf("search by contact email: %+v", got)
	}

	// Paging: the total counts all matches, and the page holds only its part.
	second := list("?page=2&pageSize=1&sort=name&direction=asc")
	if second.Total != 2 || len(second.Items) != 1 || second.Items[0].Code != "globex" {
		t.Errorf("second page: %+v", second)
	}
	if beyond := list("?page=5&pageSize=1"); beyond.Total != 2 || beyond.Items == nil || len(beyond.Items) != 0 {
		t.Errorf("a page past the end must be an empty list: %+v", beyond)
	}

	app.globex.Update().SetStatus(domain.AccountInactive).ExecX(context.Background())
	if got := list("?status=inactive"); got.Total != 1 || got.Items[0].Code != "globex" {
		t.Errorf("status filter: %+v", got)
	}

	// Values that are not allowed are refused before they come near the database.
	for _, query := range []string{
		"?sort=password_hash", "?sort=name%3BDROP%20TABLE%20tenants", "?direction=sideways",
		"?status=deleted", "?page=0", "?pageSize=1000", "?pageSize=abc", "?search=" + strings.Repeat("a", 101),
	} {
		if response := app.do("GET", "/api/v1/platform/tenants"+query, token, ""); response.Code != http.StatusUnprocessableEntity && response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 4xx", query, response.Code)
		}
	}
}

func TestRegisterOrganization(t *testing.T) {
	app := newTestApp(t)
	token := app.firstSuperAdmin()
	ctx := context.Background()

	response := app.send("POST", "/api/v1/platform/tenants", token, registrationBody(map[string]any{"adminEmail": "Bill@Initech.TEST"}))
	expectStatus(t, response, http.StatusCreated)
	created := decode[dto.TenantResponse](t, response)
	if created.Code != "initech" || created.Status != domain.AccountActive || created.ContactEmail != "bill@initech.test" {
		t.Errorf("unexpected organization: %+v", created)
	}

	// The new administrator can sign in at once, with the right role and rights.
	login := app.tryLogin("bill@initech.test", "Strong-Pass-1")
	expectStatus(t, login, http.StatusOK)
	admin := decode[dto.LoginResponse](t, login).User
	if admin.Role != domain.RoleOrgAdmin || admin.Organization.ID != created.ID {
		t.Errorf("unexpected administrator: %+v", admin)
	}

	// The standard permissions exist, so Project Managers of the organization work.
	wanted := 0
	for _, permissions := range domain.DefaultPermissions() {
		wanted += len(permissions)
	}
	if n := app.client.RolePermission.Query().CountX(ctx) - 2*wanted; n != wanted {
		t.Errorf("new organization has %d permissions, want %d", n, wanted)
	}

	entry := app.client.AuditLog.Query().Where(auditlog.Action("tenant.created")).OnlyX(ctx)
	if *entry.TenantID != created.ID || entry.ActorID == nil {
		t.Errorf("unexpected history entry: %+v", entry)
	}
}

func TestRegisterOrganizationRejectsBadInput(t *testing.T) {
	app := newTestApp(t)
	token := app.firstSuperAdmin()

	tests := []struct {
		name       string
		overrides  map[string]any
		wantStatus int
		wantFields []string
	}{
		{"missing fields", map[string]any{"name": "", "adminEmail": ""}, http.StatusUnprocessableEntity, []string{"name", "adminEmail"}},
		{"blank name", map[string]any{"name": "   "}, http.StatusUnprocessableEntity, []string{"name"}},
		{"code with capitals and spaces", map[string]any{"code": "My Code"}, http.StatusUnprocessableEntity, []string{"code"}},
		{"code with two hyphens in a row", map[string]any{"code": "a--b"}, http.StatusUnprocessableEntity, []string{"code"}},
		{"bad email", map[string]any{"adminEmail": "nope"}, http.StatusUnprocessableEntity, []string{"adminEmail"}},
		{"short password", map[string]any{"adminPassword": "a1"}, http.StatusUnprocessableEntity, []string{"adminPassword"}},
		{"password without a number", map[string]any{"adminPassword": "only-letters-here"}, http.StatusUnprocessableEntity, []string{"adminPassword"}},
		{"password longer than bcrypt allows", map[string]any{"adminPassword": strings.Repeat("a1", 40)}, http.StatusUnprocessableEntity, []string{"adminPassword"}},
		{"code already used", map[string]any{"code": "acme"}, http.StatusConflict, []string{"code"}},
		{"email already used", map[string]any{"adminEmail": "org_admin@acme.test"}, http.StatusConflict, []string{"adminEmail"}},
		{"email used with other capitals", map[string]any{"adminEmail": "ORG_ADMIN@ACME.TEST"}, http.StatusConflict, []string{"adminEmail"}},
		{"both already used", map[string]any{"code": "acme", "adminEmail": "root@platform.test"}, http.StatusConflict, []string{"code", "adminEmail"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := app.send("POST", "/api/v1/platform/tenants", token, registrationBody(tt.overrides))
			expectStatus(t, response, tt.wantStatus)
			fields := decode[dto.ErrorResponse](t, response).Error.Fields
			for _, name := range tt.wantFields {
				if fields[name] == "" {
					t.Errorf("no message for %q, got %v", name, fields)
				}
			}
		})
	}

	// None of the failed attempts may leave a half-made organization behind.
	if n := app.client.Tenant.Query().CountX(context.Background()); n != 2 {
		t.Errorf("organizations = %d, want 2", n)
	}
	expectStatus(t, app.do("POST", "/api/v1/platform/tenants", token, "not json"), http.StatusBadRequest)
}

func TestDeactivatingAnOrganization(t *testing.T) {
	app := newTestApp(t)
	superAdmin := app.firstSuperAdmin()
	member := app.login("team_member@acme.test").Token
	other := app.login("team_member@globex.test").Token
	path := "/api/v1/platform/tenants/" + app.acme.ID.String() + "/status"

	response := app.send("PATCH", path, superAdmin, map[string]any{"status": "inactive"})
	expectStatus(t, response, http.StatusOK)
	if decode[dto.TenantResponse](t, response).Status != domain.AccountInactive {
		t.Error("the organization was not deactivated")
	}

	// Members lose access at once, even with a token that has not expired.
	expectStatus(t, app.do("GET", "/api/v1/organization", member, ""), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusForbidden)
	// Other organizations are not affected.
	expectStatus(t, app.do("GET", "/api/v1/organization", other, ""), http.StatusOK)

	// Activating again gives everything back.
	expectStatus(t, app.send("PATCH", path, superAdmin, map[string]any{"status": "active"}), http.StatusOK)
	app.login("team_member@acme.test")

	// Repeating a change is harmless and is not written to the history twice.
	app.send("PATCH", path, superAdmin, map[string]any{"status": "active"})
	if n := app.client.AuditLog.Query().Where(auditlog.Action("tenant.activated")).CountX(context.Background()); n != 1 {
		t.Errorf("activation entries = %d, want 1", n)
	}

	expectStatus(t, app.send("PATCH", "/api/v1/platform/tenants/"+uuid.NewString()+"/status", superAdmin, map[string]any{"status": "inactive"}), http.StatusNotFound)
	expectStatus(t, app.send("PATCH", "/api/v1/platform/tenants/not-an-id/status", superAdmin, map[string]any{"status": "inactive"}), http.StatusNotFound)
	expectStatus(t, app.send("PATCH", path, superAdmin, map[string]any{"status": "deleted"}), http.StatusUnprocessableEntity)
}

func TestPlatformSettings(t *testing.T) {
	app := newTestApp(t)
	token := app.firstSuperAdmin()

	// Without stored rows, the safe defaults apply.
	defaults := decode[dto.SettingsDTO](t, app.do("GET", "/api/v1/platform/settings", token, ""))
	if defaults.MaxUploadMB != 10 || defaults.SessionHours != 8 {
		t.Errorf("defaults = %+v", defaults)
	}

	update := map[string]any{"supportEmail": "Help@Example.TEST", "maxUploadMb": 20, "sessionHours": 1}
	response := app.send("PUT", "/api/v1/platform/settings", token, update)
	expectStatus(t, response, http.StatusOK)
	if saved := decode[dto.SettingsDTO](t, response); saved.SupportEmail != "help@example.test" || saved.MaxUploadMB != 20 {
		t.Errorf("saved = %+v", saved)
	}
	if again := decode[dto.SettingsDTO](t, app.do("GET", "/api/v1/platform/settings", token, "")); again.SessionHours != 1 {
		t.Errorf("settings were not stored: %+v", again)
	}

	// The login length setting really changes new logins.
	login := app.login("team_member@acme.test")
	if until := time.Until(login.ExpiresAt); until > time.Hour || until < 50*time.Minute {
		t.Errorf("a login lasts %v, want about one hour", until)
	}

	// The login page may read the support address without signing in.
	info := app.do("GET", "/api/v1/public/info", "", "")
	expectStatus(t, info, http.StatusOK)
	if got := decode[dto.PublicInfoResponse](t, info).SupportEmail; got != "help@example.test" {
		t.Errorf("public support email = %q", got)
	}
	if strings.Contains(info.Body.String(), "maxUpload") {
		t.Error("the public answer shows more than it should")
	}

	// Only the entries that changed are recorded, with their old and new values.
	entry := app.client.AuditLog.Query().Where(auditlog.Action("settings.updated")).OnlyX(context.Background())
	if _, changed := entry.Details["session_hours"]; !changed {
		t.Errorf("details = %v", entry.Details)
	}

	for _, bad := range []map[string]any{
		{"supportEmail": "nope", "maxUploadMb": 5, "sessionHours": 8},
		{"supportEmail": "a@b.test", "maxUploadMb": 0, "sessionHours": 8},
		{"supportEmail": "a@b.test", "maxUploadMb": 500, "sessionHours": 8},
		{"supportEmail": "a@b.test", "maxUploadMb": 5, "sessionHours": 999},
	} {
		expectStatus(t, app.send("PUT", "/api/v1/platform/settings", token, bad), http.StatusUnprocessableEntity)
	}
}

func TestPlatformActivityShowsOnlyPlatformMatters(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	token := app.firstSuperAdmin()

	// An organization member signs in, and works on a project. Only the first is
	// the platform's business.
	app.login("team_member@acme.test")
	app.client.AuditLog.Create().SetTenantID(app.acme.ID).SetAction("project.created").SetEntityType("project").ExecX(ctx)
	app.send("POST", "/api/v1/platform/tenants", token, registrationBody(nil))

	page := decode[dto.PageResponse[dto.ActivityResponse]](t, app.do("GET", "/api/v1/platform/activity?pageSize=100", token, ""))
	actions := map[string]bool{}
	for _, item := range page.Items {
		actions[item.Action] = true
		if item.Action == "auth.login" && item.Actor == "Test User" && item.Organization == "acme Ltd" {
			t.Errorf("the name of an organization member is shown: %+v", item)
		}
	}
	if actions["project.created"] {
		t.Error("business activity of an organization is visible to the Super Admin")
	}
	if !actions["tenant.created"] || !actions["auth.login"] {
		t.Errorf("platform activity is missing: %v", actions)
	}

	// The category filter narrows the list.
	filtered := decode[dto.PageResponse[dto.ActivityResponse]](t, app.do("GET", "/api/v1/platform/activity?category=organizations", token, ""))
	for _, item := range filtered.Items {
		if !strings.HasPrefix(item.Action, "tenant.") {
			t.Errorf("unexpected entry in category: %s", item.Action)
		}
	}
	expectStatus(t, app.do("GET", "/api/v1/platform/activity?category=projects", token, ""), http.StatusUnprocessableEntity)
}

// supportRequest asks for access to the organization and returns the new request.
func (a *testApp) supportRequest(token string, tenantID uuid.UUID) dto.SupportGrantResponse {
	a.t.Helper()
	expectStatus(a.t, a.send("POST", "/api/v1/platform/support-access", token,
		map[string]any{"organizationId": tenantID, "reason": "Customer reported a problem."}), http.StatusNoContent)
	page := decode[dto.PageResponse[dto.SupportGrantResponse]](a.t, a.do("GET", "/api/v1/platform/support-access", token, ""))
	return page.Items[0]
}

func TestSupportAccessFlow(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	superAdmin := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token
	acmeProject := app.client.Project.Create().SetTenantID(app.acme.ID).SetName("Acme secret project").
		SetStartDate(time.Now()).SetManagerID(app.client.User.Query().FirstX(ctx).ID).SaveX(ctx)
	app.client.Project.Create().SetTenantID(app.globex.ID).SetName("Globex secret project").
		SetStartDate(time.Now()).SetManagerID(app.client.User.Query().FirstX(ctx).ID).SaveX(ctx)

	grant := app.supportRequest(superAdmin, app.acme.ID)
	if grant.Status != "pending" || grant.Organization.ID != app.acme.ID {
		t.Fatalf("unexpected request: %+v", grant)
	}
	workspace := "/api/v1/platform/support-access/" + grant.ID.String() + "/workspace"

	// Without approval, the Super Admin sees nothing, and cannot ask twice.
	expectStatus(t, app.do("GET", workspace, superAdmin, ""), http.StatusForbidden)
	expectStatus(t, app.send("POST", "/api/v1/platform/support-access", superAdmin,
		map[string]any{"organizationId": app.acme.ID, "reason": "Again"}), http.StatusConflict)

	// The administrator of another organization cannot even see the request.
	globexAdmin := app.login("org_admin@globex.test").Token
	approve := "/api/v1/support-access/" + grant.ID.String() + "/approve"
	expectStatus(t, app.send("POST", approve, globexAdmin, map[string]any{"hours": 4}), http.StatusNotFound)
	if page := decode[dto.PageResponse[dto.SupportGrantResponse]](t, app.do("GET", "/api/v1/support-access", globexAdmin, "")); page.Total != 0 {
		t.Errorf("another organization sees %d requests", page.Total)
	}
	// Members who are not administrators cannot decide.
	for _, role := range []string{"project_manager", "team_member"} {
		token := app.login(role + "@acme.test").Token
		expectStatus(t, app.send("POST", approve, token, map[string]any{"hours": 4}), http.StatusForbidden)
	}

	// The right administrator approves, only for the allowed durations.
	expectStatus(t, app.send("POST", approve, acmeAdmin, map[string]any{"hours": 5}), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("POST", approve, acmeAdmin, map[string]any{"hours": 4}), http.StatusNoContent)
	expectStatus(t, app.send("POST", approve, acmeAdmin, map[string]any{"hours": 4}), http.StatusConflict)

	response := app.do("GET", workspace, superAdmin, "")
	expectStatus(t, response, http.StatusOK)
	view := decode[dto.SupportViewResponse](t, response)
	if view.Organization.ID != app.acme.ID || view.Users != 3 || view.Projects != 1 || len(view.Newest) != 1 || view.Newest[0].ID != acmeProject.ID {
		t.Errorf("unexpected view: %+v", view)
	}
	if strings.Contains(response.Body.String(), "Globex secret project") {
		t.Error("the view contains data of another organization")
	}
	if until := time.Until(view.ExpiresAt); until > 4*time.Hour || until < 3*time.Hour {
		t.Errorf("access lasts %v, want about 4 hours", until)
	}

	// The organization can see in its own history that support looked.
	if n := app.client.AuditLog.Query().Where(auditlog.Action("support.viewed"), auditlog.TenantID(app.acme.ID)).CountX(ctx); n != 1 {
		t.Errorf("view entries in the history of the organization = %d, want 1", n)
	}

	// The organization takes the access back, and it ends at once.
	revoke := "/api/v1/support-access/" + grant.ID.String() + "/revoke"
	expectStatus(t, app.do("POST", revoke, acmeAdmin, ""), http.StatusNoContent)
	expectStatus(t, app.do("GET", workspace, superAdmin, ""), http.StatusForbidden)
	expectStatus(t, app.do("POST", revoke, acmeAdmin, ""), http.StatusConflict)
}

func TestSupportAccessExpires(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	superAdmin := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token

	grant := app.supportRequest(superAdmin, app.acme.ID)
	expectStatus(t, app.send("POST", "/api/v1/support-access/"+grant.ID.String()+"/approve", acmeAdmin, map[string]any{"hours": 1}), http.StatusNoContent)

	// Time passes. No background job is needed, because every request checks it.
	app.client.SupportAccessGrant.UpdateOneID(grant.ID).SetExpiresAt(time.Now().Add(-time.Minute)).ExecX(ctx)
	expectStatus(t, app.do("GET", "/api/v1/platform/support-access/"+grant.ID.String()+"/workspace", superAdmin, ""), http.StatusForbidden)

	page := decode[dto.PageResponse[dto.SupportGrantResponse]](t, app.do("GET", "/api/v1/platform/support-access", superAdmin, ""))
	if page.Items[0].Status != "expired" {
		t.Errorf("status = %q, want expired", page.Items[0].Status)
	}
	// An expired access is over, so a new request is allowed.
	app.supportRequest(superAdmin, app.acme.ID)
}

func TestSupportAccessRejectedAndWithdrawn(t *testing.T) {
	app := newTestApp(t)
	superAdmin := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token

	grant := app.supportRequest(superAdmin, app.acme.ID)
	expectStatus(t, app.do("POST", "/api/v1/support-access/"+grant.ID.String()+"/reject", acmeAdmin, ""), http.StatusNoContent)
	workspace := "/api/v1/platform/support-access/" + grant.ID.String() + "/workspace"
	expectStatus(t, app.do("GET", workspace, superAdmin, ""), http.StatusForbidden)
	// A rejected request cannot be approved afterwards.
	expectStatus(t, app.send("POST", "/api/v1/support-access/"+grant.ID.String()+"/approve", acmeAdmin, map[string]any{"hours": 1}), http.StatusConflict)

	// The Super Admin withdraws a new request. It cannot be approved any more.
	second := app.supportRequest(superAdmin, app.acme.ID)
	expectStatus(t, app.do("POST", "/api/v1/platform/support-access/"+second.ID.String()+"/end", superAdmin, ""), http.StatusNoContent)
	expectStatus(t, app.send("POST", "/api/v1/support-access/"+second.ID.String()+"/approve", acmeAdmin, map[string]any{"hours": 1}), http.StatusConflict)
}

func TestSupportAccessCannotBeUsedByAnotherSuperAdmin(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	first := app.firstSuperAdmin()
	acmeAdmin := app.login("org_admin@acme.test").Token

	hash, _ := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	app.client.User.Create().SetFullName("Second Admin").SetEmail("second@platform.test").
		SetPasswordHash(string(hash)).SetRole(domain.RoleSuperAdmin).ExecX(ctx)
	second := app.login("second@platform.test").Token

	grant := app.supportRequest(first, app.acme.ID)
	expectStatus(t, app.send("POST", "/api/v1/support-access/"+grant.ID.String()+"/approve", acmeAdmin, map[string]any{"hours": 4}), http.StatusNoContent)

	// The approval belongs to the person who asked, and to nobody else.
	for _, request := range [][2]string{
		{"GET", "/api/v1/platform/support-access/" + grant.ID.String() + "/workspace"},
		{"POST", "/api/v1/platform/support-access/" + grant.ID.String() + "/end"},
	} {
		expectStatus(t, app.do(request[0], request[1], second, ""), http.StatusNotFound)
	}
	if page := decode[dto.PageResponse[dto.SupportGrantResponse]](t, app.do("GET", "/api/v1/platform/support-access", second, "")); page.Total != 0 {
		t.Errorf("the second Super Admin sees %d requests of the first", page.Total)
	}
	expectStatus(t, app.do("GET", "/api/v1/platform/support-access/"+grant.ID.String()+"/workspace", first, ""), http.StatusOK)
}

func TestSupportRequestRules(t *testing.T) {
	app := newTestApp(t)
	token := app.firstSuperAdmin()
	body := func(id any, reason string) map[string]any {
		return map[string]any{"organizationId": id, "reason": reason}
	}

	expectStatus(t, app.send("POST", "/api/v1/platform/support-access", token, body(uuid.New(), "Help")), http.StatusNotFound)
	expectStatus(t, app.send("POST", "/api/v1/platform/support-access", token, body(app.acme.ID, "   ")), http.StatusUnprocessableEntity)
	expectStatus(t, app.send("POST", "/api/v1/platform/support-access", token, body("not-an-id", "Help")), http.StatusBadRequest)

	// Nobody could approve for an inactive organization.
	app.globex.Update().SetStatus(domain.AccountInactive).ExecX(context.Background())
	expectStatus(t, app.send("POST", "/api/v1/platform/support-access", token, body(app.globex.ID, "Help")), http.StatusConflict)
}
