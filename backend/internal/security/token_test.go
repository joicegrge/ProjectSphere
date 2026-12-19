package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const secret = "a-test-secret-with-32-characters"

func TestTokenRoundTrip(t *testing.T) {
	manager := NewTokenManager(secret)
	want := TokenClaims{UserID: uuid.New(), Version: 3}

	token, _, err := manager.Issue(want, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, err := manager.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("claims = %+v, want %+v", got, want)
	}
}

// TestForgedTokensAreRefused tries the classic attacks on JWTs.
func TestForgedTokensAreRefused(t *testing.T) {
	manager := NewTokenManager(secret)
	claims := TokenClaims{UserID: uuid.New(), Version: 1}

	expired, _, _ := manager.Issue(claims, -time.Minute)
	otherSecret, _, _ := NewTokenManager("another-secret-with-32-characters").Issue(claims, time.Hour)

	// sign builds a token by hand, the way an attacker would.
	sign := func(method jwt.SigningMethod, key any, registered jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, jwtClaims{Version: 1, RegisteredClaims: registered}).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	valid := jwt.RegisteredClaims{
		Issuer: tokenIssuer, Subject: claims.UserID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	wrongIssuer, noExpiry := valid, valid
	wrongIssuer.Issuer = "someone-else"
	noExpiry.ExpiresAt = nil

	tokens := map[string]string{
		"empty":             "",
		"garbage":           "not.a.token",
		"expired":           expired,
		"other secret":      otherSecret,
		"no signature":      sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"other algorithm":   sign(jwt.SigningMethodHS512, []byte(secret), valid),
		"wrong issuer":      sign(jwt.SigningMethodHS256, []byte(secret), wrongIssuer),
		"without an expiry": sign(jwt.SigningMethodHS256, []byte(secret), noExpiry),
	}
	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			if _, err := manager.Parse(token); err == nil {
				t.Error("the token was accepted")
			}
		})
	}
}
