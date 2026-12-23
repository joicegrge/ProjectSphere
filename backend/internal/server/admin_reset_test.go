package server

import (
	"net/http"
	"testing"

	"projectsphere/backend/internal/dto"
)

func TestSuperAdminResetsOnlyAdministratorPasswords(t *testing.T) {
	app := newTestApp(t)
	root := app.firstSuperAdmin()
	admin := app.login("org_admin@acme.test")
	tenant := admin.User.Organization.ID
	base := "/api/v1/platform/tenants/" + tenant.String() + "/admins"
	body := map[string]any{"password": "Temporary-pass-9"}

	response := app.send("GET", base, root, nil)
	expectStatus(t, response, http.StatusOK)
	admins := decode[[]dto.TenantAdminResponse](t, response)
	if len(admins) != 1 || admins[0].ID != admin.User.ID {
		t.Fatalf("administrators = %+v", admins)
	}

	// Organization users cannot use this, and it reaches no other role or organization.
	path := base + "/" + admin.User.ID.String() + "/password"
	expectStatus(t, app.send("POST", path, admin.Token, body), http.StatusForbidden)
	for _, email := range []string{"team_member@acme.test", "org_admin@globex.test"} {
		other := base + "/" + app.userID(email).String() + "/password"
		expectStatus(t, app.send("POST", other, root, body), http.StatusNotFound)
	}

	expectStatus(t, app.send("POST", path, root, body), http.StatusNoContent)
	expectStatus(t, app.do("GET", "/api/v1/auth/me", admin.Token, ""), http.StatusUnauthorized)
	expectStatus(t, app.tryLogin("org_admin@acme.test", "Temporary-pass-9"), http.StatusOK)
}
