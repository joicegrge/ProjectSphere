package server

import (
	"net/http"
	"testing"
	"time"

	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/security"
)

func TestTwoFactorSignIn(t *testing.T) {
	app := newTestApp(t)
	const email = "org_admin@acme.test"
	password := map[string]any{"currentPassword": testPassword}

	member := app.login("team_member@acme.test").Token
	expectStatus(t, app.send("POST", "/api/v1/auth/2fa/setup", member, password), http.StatusForbidden)

	session := app.login(email).Token
	response := app.send("POST", "/api/v1/auth/2fa/setup", session, password)
	expectStatus(t, response, http.StatusOK)
	secret := decode[dto.TwoFactorSetupResponse](t, response).Secret
	now := func(offset int64) string {
		return security.TOTPCode(secret, security.TOTPStep(time.Now())+offset)
	}
	login := func(code string) int {
		return app.send("POST", "/api/v1/auth/login", "",
			map[string]any{"email": email, "password": testPassword, "code": code}).Code
	}

	// Until the first code is confirmed, the password alone still works.
	if status := login(""); status != http.StatusOK {
		t.Fatalf("login before confirming = %d", status)
	}
	expectStatus(t, app.send("POST", "/api/v1/auth/2fa/enable", session, map[string]any{"code": now(0)}),
		http.StatusNoContent)
	expectStatus(t, app.do("GET", "/api/v1/auth/me", session, ""), http.StatusUnauthorized)

	if status := login(""); status != http.StatusUnauthorized {
		t.Errorf("password alone = %d, want 401", status)
	}
	used := now(0)
	if status := login(used); status != http.StatusOK {
		t.Fatalf("login with code = %d", status)
	}
	if status := login(used); status != http.StatusUnauthorized {
		t.Errorf("a used code worked again: %d", status)
	}

	// Guessing is stopped.
	status := 0
	for range 6 {
		status = login("000000x")
	}
	if status != http.StatusTooManyRequests {
		t.Errorf("after many wrong codes = %d, want 429", status)
	}
}

func TestARecoveryCodeSwitchesTwoFactorOff(t *testing.T) {
	app := newTestApp(t)
	const email, next = "org_admin@acme.test", "Brand-new-pass-7"
	session := app.login(email).Token
	recovery := app.recoveryCode(session)

	response := app.send("POST", "/api/v1/auth/2fa/setup", session, map[string]any{"currentPassword": testPassword})
	secret := decode[dto.TwoFactorSetupResponse](t, response).Secret
	code := security.TOTPCode(secret, security.TOTPStep(time.Now()))
	expectStatus(t, app.send("POST", "/api/v1/auth/2fa/enable", session, map[string]any{"code": code}),
		http.StatusNoContent)

	// The phone is lost: the recovery code gives the account back.
	if status := app.recover(email, recovery, next); status != http.StatusNoContent {
		t.Fatalf("recover = %d", status)
	}
	expectStatus(t, app.send("POST", "/api/v1/auth/login", "",
		map[string]any{"email": email, "password": next}), http.StatusOK)
}
