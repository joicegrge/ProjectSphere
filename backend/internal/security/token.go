package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// tokenIssuer marks our tokens, so tokens made for another system are refused.
const tokenIssuer = "projectsphere"

// ErrInvalidToken covers every reason to refuse a token. The exact reason is not
// given, because it would only help an attacker.
var ErrInvalidToken = errors.New("invalid token")

// TokenClaims is the information stored inside a token.
//
// The role and tenant are left out on purpose. They are read from the database on
// every request, so a change takes effect at once and a token cannot claim them.
type TokenClaims struct {
	UserID  uuid.UUID
	Version int // must equal users.token_version
}

// jwtClaims is the JSON form of TokenClaims.
type jwtClaims struct {
	Version int `json:"ver"`
	jwt.RegisteredClaims
}

// TokenManager creates and checks JSON Web Tokens (JWT).
//
// A JWT is signed, not encrypted: anyone can read it, but nobody can change it
// without the secret. Never put private data in it.
type TokenManager struct{ secret []byte }

// NewTokenManager creates a manager that signs with the given secret.
func NewTokenManager(secret string) *TokenManager {
	return &TokenManager{secret: []byte(secret)}
}

// Issue creates a signed token that stops working after the given duration.
func (m *TokenManager) Issue(claims TokenClaims, lifetime time.Duration) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(lifetime)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims{
		Version: claims.Version,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   claims.UserID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	})

	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return signed, expiresAt, nil
}

// Parse checks the signature, issuer and expiry, and returns the claims.
func (m *TokenManager) Parse(raw string) (TokenClaims, error) {
	var claims jwtClaims
	_, err := jwt.ParseWithClaims(raw, &claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		// Accept only our algorithm. Otherwise an attacker could send a token
		// that says "alg: none" and skip the signature.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return TokenClaims{}, ErrInvalidToken
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return TokenClaims{}, ErrInvalidToken
	}
	return TokenClaims{UserID: userID, Version: claims.Version}, nil
}
