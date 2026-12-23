package server

import (
	"net/http"
	"testing"

	"projectsphere/backend/internal/dto"
)

func (a *testApp) recoveryCode(token string) string {
	a.t.Helper()
	response := a.send("POST", "/api/v1/auth/recovery-code", token, map[string]any{"currentPassword": testPassword})
	expectStatus(a.t, response, http.StatusOK)
	return decode[dto.RecoveryCodeResponse](a.t, response).Code
}

func (a *testApp) recover(email, code, password string) int {
	a.t.Helper()
	return a.send("POST", "/api/v1/auth/recover", "",
		map[string]any{"email": email, "code": code, "newPassword": password}).Code
}

func TestOnlyAdministratorsGetARecoveryCode(t *testing.T) {
	app := newTestApp(t)
	body := map[string]any{"currentPassword": testPassword}
	expectStatus(t, app.send("POST", "/api/v1/auth/recovery-code", "", body), http.StatusUnauthorized)
	member := app.login("team_member@acme.test").Token
	expectStatus(t, app.send("POST", "/api/v1/auth/recovery-code", member, body), http.StatusForbidden)
	admin := app.login("org_admin@acme.test").Token
	expectStatus(t, app.send("POST", "/api/v1/auth/recovery-code", admin,
		map[string]any{"currentPassword": "wrong-pass-1"}), http.StatusUnprocessableEntity)
}

func TestAForgottenPasswordIsReplacedWithTheCode(t *testing.T) {
	app := newTestApp(t)
	session := app.login("org_admin@acme.test").Token
	code := app.recoveryCode(session)
	const email, next = "org_admin@acme.test", "Brand-new-pass-7"

	// A wrong code, another account and a weak password are all refused.
	for _, status := range []int{
		app.recover(email, "AAAAA-BBBBB-CCCCC-DDDDD", next),
		app.recover("org_admin@globex.test", code, next),
		app.recover("nobody@acme.test", code, next),
		app.recover(email, code, "short"),
	} {
		if status != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", status)
		}
	}

	if status := app.recover(email, code, next); status != http.StatusNoContent {
		t.Fatalf("recover = %d", status)
	}
	// Old sessions and the old password stop working, and the code works only once.
	expectStatus(t, app.do("GET", "/api/v1/auth/me", session, ""), http.StatusUnauthorized)
	expectStatus(t, app.send("POST", "/api/v1/auth/login", "",
		map[string]any{"email": email, "password": testPassword}), http.StatusUnauthorized)
	expectStatus(t, app.send("POST", "/api/v1/auth/login", "",
		map[string]any{"email": email, "password": next}), http.StatusOK)
	if status := app.recover(email, code, "Another-pass-9"); status != http.StatusUnprocessableEntity {
		t.Errorf("a used code worked again: %d", status)
	}
}
