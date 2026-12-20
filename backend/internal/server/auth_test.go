package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/testdb"
)

const testPassword = "Correct-Horse-1"

// testApp is the complete API on a real database, with two organizations.
type testApp struct {
	t      *testing.T
	router *gin.Engine
	client *ent.Client

	uploadDir    string // where the API keeps uploaded files
	acme, globex *ent.Tenant
}

// newTestApp creates the organizations "acme" and "globex" with one user for each
// role (such as org_admin@acme.test), and a Super Admin root@platform.test.
func newTestApp(t *testing.T) *testApp {
	t.Helper()
	ctx := context.Background()
	db := testdb.New(t)
	client := database.NewEntClient(db)

	// The cheapest hash keeps the tests fast. Real passwords use HashPassword.
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	newUser := func(email string, role domain.Role) *ent.UserCreate {
		return client.User.Create().SetFullName("Test User").SetEmail(email).
			SetPasswordHash(string(hash)).SetRole(role)
	}
	newTenant := func(code string) *ent.Tenant {
		tenant := client.Tenant.Create().SetName(code + " Ltd").SetCode(code).
			SetContactName("Contact").SetContactEmail("contact@" + code + ".test").SaveX(ctx)
		for _, role := range []domain.Role{domain.RoleOrgAdmin, domain.RoleProjectManager, domain.RoleTeamMember} {
			newUser(string(role)+"@"+code+".test", role).SetTenantID(tenant.ID).ExecX(ctx)
		}
		for role, permissions := range domain.DefaultPermissions() {
			for _, permission := range permissions {
				client.RolePermission.Create().SetTenantID(tenant.ID).
					SetRole(role).SetPermission(permission).ExecX(ctx)
			}
		}
		return tenant
	}

	app := &testApp{t: t, client: client, uploadDir: t.TempDir(), acme: newTenant("acme"), globex: newTenant("globex")}
	newUser("root@platform.test", domain.RoleSuperAdmin).ExecX(ctx)

	cfg := config.Config{AppEnv: config.EnvTest, JWTSecret: testSecret, UploadDir: app.uploadDir}
	app.router, err = NewRouter(cfg, slog.New(slog.DiscardHandler), db, client)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

// do sends a request. An empty token sends no Authorization header.
func (a *testApp) do(method, path, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	a.router.ServeHTTP(recorder, request)
	return recorder
}

// tryLogin returns the raw response of a login.
func (a *testApp) tryLogin(email, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(dto.LoginRequest{Email: email, Password: password})
	return a.do(http.MethodPost, "/api/v1/auth/login", "", string(body))
}

// login signs in and must succeed.
func (a *testApp) login(email string) dto.LoginResponse {
	a.t.Helper()
	response := a.tryLogin(email, testPassword)
	expectStatus(a.t, response, http.StatusOK)
	return decode[dto.LoginResponse](a.t, response)
}

func expectStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("status = %d, want %d, body: %s", response.Code, want, response.Body)
	}
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return value
}

func TestLoginReturnsTheRightUser(t *testing.T) {
	app := newTestApp(t)

	// Capital letters and spaces around the email are accepted.
	admin := app.login("Org_Admin@ACME.test")
	if admin.User.Role != domain.RoleOrgAdmin || admin.User.Organization.ID != app.acme.ID {
		t.Errorf("unexpected user: %+v", admin.User)
	}
	if len(admin.User.Permissions) != len(domain.Permission("").Values()) {
		t.Error("an organization admin must have every permission")
	}

	member := app.login("team_member@acme.test")
	if len(member.User.Permissions) != len(domain.DefaultPermissions()[domain.RoleTeamMember]) {
		t.Errorf("unexpected permissions: %v", member.User.Permissions)
	}

	root := app.login("root@platform.test")
	if root.User.Organization != nil || len(root.User.Permissions) != 0 {
		t.Errorf("a super admin must have no organization rights: %+v", root.User)
	}

	// The hash must never leave the server.
	me := app.do(http.MethodGet, "/api/v1/auth/me", admin.Token, "")
	expectStatus(t, me, http.StatusOK)
	if strings.Contains(strings.ToLower(me.Body.String()), "hash") {
		t.Error("the response contains the password hash")
	}
}

func TestLoginFailures(t *testing.T) {
	app := newTestApp(t)

	// A wrong password and an unknown email must look exactly the same.
	wrongPassword := app.tryLogin("org_admin@acme.test", "wrong")
	unknownEmail := app.tryLogin("nobody@acme.test", "wrong")
	expectStatus(t, wrongPassword, http.StatusUnauthorized)
	expectStatus(t, unknownEmail, http.StatusUnauthorized)
	first := decode[dto.ErrorResponse](t, wrongPassword).Error
	second := decode[dto.ErrorResponse](t, unknownEmail).Error
	if first.Code != second.Code || first.Message != second.Message {
		t.Error("the responses show whether an email exists")
	}

	// Invalid fields are named, so the form can mark them.
	invalid := app.tryLogin("not-an-email", "")
	expectStatus(t, invalid, http.StatusUnprocessableEntity)
	fields := decode[dto.ErrorResponse](t, invalid).Error.Fields
	if fields["email"] == "" || fields["password"] == "" {
		t.Errorf("fields = %v", fields)
	}

	expectStatus(t, app.do(http.MethodPost, "/api/v1/auth/login", "", "{broken"), http.StatusBadRequest)
}

func TestLoginIsBlockedAfterTooManyAttempts(t *testing.T) {
	app := newTestApp(t)
	for range 5 {
		expectStatus(t, app.tryLogin("org_admin@acme.test", "wrong"), http.StatusUnauthorized)
	}
	// Even the right password is refused now, so guessing gives no answer.
	expectStatus(t, app.tryLogin("org_admin@acme.test", testPassword), http.StatusTooManyRequests)
	// Other accounts still work.
	app.login("team_member@acme.test")
}

// TestFakeIPCannotAvoidLimit sends a different X-Forwarded-For header each time.
func TestFakeIPCannotAvoidLimit(t *testing.T) {
	app := newTestApp(t)
	var last int
	for _, ip := range []string{"1.1.1.1", "1.1.1.2", "1.1.1.3", "1.1.1.4", "1.1.1.5", "1.1.1.6"} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"email":"org_admin@acme.test","password":"wrong"}`))
		request.Header.Set("X-Forwarded-For", ip)
		recorder := httptest.NewRecorder()
		app.router.ServeHTTP(recorder, request)
		last = recorder.Code
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", last)
	}
}

func TestLogoutEndsEverySession(t *testing.T) {
	app := newTestApp(t)
	laptop := app.login("org_admin@acme.test").Token
	phone := app.login("org_admin@acme.test").Token

	expectStatus(t, app.do(http.MethodPost, "/api/v1/auth/logout", laptop, ""), http.StatusNoContent)

	for _, token := range []string{laptop, phone} {
		expectStatus(t, app.do(http.MethodGet, "/api/v1/auth/me", token, ""), http.StatusUnauthorized)
	}
	app.login("org_admin@acme.test") // signing in again works
}

// TestDeactivationWorksImmediately uses tokens that have not expired yet.
func TestDeactivationWorksImmediately(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	acmeUser := app.login("team_member@acme.test")
	globexUser := app.login("team_member@globex.test")

	app.client.User.UpdateOneID(acmeUser.User.ID).SetStatus(domain.AccountInactive).ExecX(ctx)
	app.globex.Update().SetStatus(domain.AccountInactive).ExecX(ctx)

	for _, token := range []string{acmeUser.Token, globexUser.Token} {
		expectStatus(t, app.do(http.MethodGet, "/api/v1/auth/me", token, ""), http.StatusUnauthorized)
	}
	expectStatus(t, app.tryLogin("team_member@acme.test", testPassword), http.StatusForbidden)
	expectStatus(t, app.tryLogin("org_admin@globex.test", testPassword), http.StatusForbidden)
	// Without the right password, nobody learns that the account is inactive.
	expectStatus(t, app.tryLogin("team_member@acme.test", "wrong"), http.StatusUnauthorized)
}

// TestRoleAccess checks every role against every protected area.
func TestRoleAccess(t *testing.T) {
	app := newTestApp(t)
	const platform, organization = "/api/v1/platform/tenants/totals", "/api/v1/organization"

	tests := []struct {
		email                    string
		wantPlatform, wantTenant int
	}{
		{"root@platform.test", http.StatusOK, http.StatusForbidden},
		{"org_admin@acme.test", http.StatusForbidden, http.StatusOK},
		{"project_manager@acme.test", http.StatusForbidden, http.StatusOK},
		{"team_member@acme.test", http.StatusForbidden, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			token := app.login(tt.email).Token
			expectStatus(t, app.do(http.MethodGet, platform, token, ""), tt.wantPlatform)
			expectStatus(t, app.do(http.MethodGet, organization, token, ""), tt.wantTenant)
		})
	}
	for _, path := range []string{platform, organization, "/api/v1/auth/me"} {
		expectStatus(t, app.do(http.MethodGet, path, "", ""), http.StatusUnauthorized)
		expectStatus(t, app.do(http.MethodGet, path, "forged.token.here", ""), http.StatusUnauthorized)
	}
}

// TestTenantCannotBeChosen is an Acme user who tries to reach Globex by adding its
// ID wherever a careless server might read it.
func TestTenantCannotBeChosen(t *testing.T) {
	app := newTestApp(t)
	token := app.login("org_admin@acme.test").Token
	globexID := app.globex.ID.String()

	request := httptest.NewRequest(http.MethodGet,
		"/api/v1/organization?tenant_id="+globexID+"&tenantId="+globexID,
		strings.NewReader(`{"tenantId":"`+globexID+`"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("X-Tenant-ID", globexID)
	recorder := httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)

	expectStatus(t, recorder, http.StatusOK)
	if got := decode[dto.OrganizationResponse](t, recorder); got.ID != app.acme.ID {
		t.Errorf("an Acme user received the organization %q", got.Name)
	}
}

// TestLoginIsAudited checks that the history has the right tenant and actor.
func TestLoginIsAudited(t *testing.T) {
	app := newTestApp(t)
	user := app.login("org_admin@acme.test").User
	app.tryLogin("org_admin@acme.test", "wrong")

	ctx := context.Background()
	success := app.client.AuditLog.Query().Where(auditlog.Action("auth.login")).OnlyX(ctx)
	if *success.TenantID != app.acme.ID || *success.ActorID != user.ID {
		t.Errorf("unexpected entry: %+v", success)
	}
	failure := app.client.AuditLog.Query().Where(auditlog.Action("auth.login_failed")).OnlyX(ctx)
	if failure.ActorID != nil {
		t.Error("nobody was logged in, so a failed login must have no actor")
	}
}
