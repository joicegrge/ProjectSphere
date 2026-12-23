// Package services contains the business rules. Services know nothing about HTTP,
// and they reach the database only through repositories.
package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
)

const (
	// How long a login lasts with "Remember me". Without it, the platform setting
	// decides.
	rememberedLifetime = 7 * 24 * time.Hour

	// Limits for guessing passwords. The first is for one account from one
	// address, the second for one address that tries many accounts.
	attemptWindow         = 15 * time.Minute
	maxAttemptsPerAccount = 5
	maxAttemptsPerIP      = 50
)

// AuthService handles login, logout and checking who is making a request.
type AuthService struct {
	store         *repositories.Store
	tokens        *security.TokenManager
	settings      *SettingsService
	accountLimit  *security.AttemptLimiter
	addressLimit  *security.AttemptLimiter
	unknownUserPW string // hash that is checked when the email does not exist
	// Six digits can be guessed, so wrong codes are counted for each user.
	codeLimit *security.AttemptLimiter
	secrets   *security.SecretBox
}

// LoginInput is the data needed to log in.
type LoginInput struct {
	Email      string
	Password   string
	Code       string // second factor, empty on the first step
	RememberMe bool
	IPAddress  string
}

// Session is the result of a successful login.
type Session struct {
	Token     string
	ExpiresAt time.Time
	Profile   Profile
}

// Profile is the logged-in user with everything the frontend needs to know.
type Profile struct {
	User        *ent.User // its tenant is loaded too, and is nil for a Super Admin
	Permissions []domain.Permission
}

// NewAuthService creates the service.
func NewAuthService(store *repositories.Store, tokens *security.TokenManager, settings *SettingsService, secrets *security.SecretBox) (*AuthService, error) {
	unknownUserPW, err := security.HashPassword("no user has this password")
	if err != nil {
		return nil, err
	}
	return &AuthService{
		store:         store,
		tokens:        tokens,
		settings:      settings,
		accountLimit:  security.NewAttemptLimiter(maxAttemptsPerAccount, attemptWindow),
		addressLimit:  security.NewAttemptLimiter(maxAttemptsPerIP, attemptWindow),
		unknownUserPW: unknownUserPW,
		codeLimit:     security.NewAttemptLimiter(maxAttemptsPerAccount, attemptWindow),
		secrets:       secrets,
	}, nil
}

// Login checks the email and password and creates a token.
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*Session, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	accountKey := input.IPAddress + "|" + email

	// 1. Stop password guessing before doing any work.
	if !s.addressLimit.Take(input.IPAddress) || !s.accountLimit.Take(accountKey) {
		return nil, apperror.New(http.StatusTooManyRequests, "too_many_attempts",
			"Too many sign-in attempts. Please wait 15 minutes and try again.")
	}

	// 2. Find the user. For an unknown email we still check a password hash, so
	// both cases take equally long and nobody can find out which emails exist.
	user, err := s.store.Users.FindByEmail(ctx, email)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("find user for login: %w", err)
	}
	hash := s.unknownUserPW
	if user != nil {
		hash = user.PasswordHash
	}
	if !security.PasswordMatches(hash, input.Password) || user == nil {
		if user != nil {
			if err := s.store.Audit.Record(ctx, loginEntry(user, "auth.login_failed", input.IPAddress)); err != nil {
				return nil, fmt.Errorf("record failed login: %w", err)
			}
		}
		// The same message for both cases, for the same reason.
		return nil, apperror.New(http.StatusUnauthorized, "invalid_credentials",
			"The email or password is incorrect.")
	}

	// The password was right, so these attempts do not count as guessing.
	s.accountLimit.Reset(accountKey)
	s.addressLimit.Refund(input.IPAddress)

	// 3. Only now, with the right password, do we say that an account is inactive.
	if !canSignIn(user) {
		return nil, apperror.New(http.StatusForbidden, "account_inactive",
			"Your account or organization is inactive. Please contact your administrator.")
	}

	if user.TotpEnabled {
		if err := s.checkSecondFactor(ctx, user, input); err != nil {
			return nil, err
		}
	}

	// 4. Create the token and load the profile.
	settings, err := s.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	lifetime := time.Duration(settings.SessionHours) * time.Hour
	if input.RememberMe {
		lifetime = rememberedLifetime
	}
	token, expiresAt, err := s.tokens.Issue(
		security.TokenClaims{UserID: user.ID, Version: user.TokenVersion}, lifetime)
	if err != nil {
		return nil, err
	}
	profile, err := s.profileOf(ctx, user)
	if err != nil {
		return nil, err
	}

	// 5. Save the login time and the history entry together.
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.RecordLogin(ctx, user.ID); err != nil {
			return err
		}
		entry := loginEntry(user, "auth.login", input.IPAddress)
		entry.ActorID = &user.ID
		return tx.Audit.Record(ctx, entry)
	})
	if err != nil {
		return nil, fmt.Errorf("record login: %w", err)
	}

	return &Session{Token: token, ExpiresAt: expiresAt, Profile: *profile}, nil
}

// Authenticate turns a token into the identity of the user. It runs on every
// protected request and reads the current role, tenant and status from the
// database, so a deactivated user loses access immediately.
func (s *AuthService) Authenticate(ctx context.Context, token string) (domain.Identity, error) {
	expired := apperror.Unauthorized("Your session has ended. Please sign in again.")

	claims, err := s.tokens.Parse(token)
	if err != nil {
		return domain.Identity{}, expired
	}

	user, err := s.store.Users.FindSelf(ctx, claims.UserID)
	if ent.IsNotFound(err) {
		return domain.Identity{}, expired
	}
	if err != nil {
		return domain.Identity{}, fmt.Errorf("load user of token: %w", err)
	}
	if user.TokenVersion != claims.Version || !canSignIn(user) {
		return domain.Identity{}, expired
	}

	return domain.Identity{UserID: user.ID, TenantID: user.TenantID, Role: user.Role}, nil
}

// Logout makes all tokens of the user invalid, on every device.
func (s *AuthService) Logout(ctx context.Context, identity domain.Identity, ipAddress string) error {
	return s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.RevokeTokens(ctx, identity.UserID); err != nil {
			return fmt.Errorf("revoke tokens: %w", err)
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			TenantID: identity.TenantID, ActorID: &identity.UserID,
			Action: "auth.logout", EntityType: "user", EntityID: &identity.UserID,
			IPAddress: ipAddress,
		})
	})
}

// CurrentProfile returns the profile of the logged-in user.
func (s *AuthService) CurrentProfile(ctx context.Context, identity domain.Identity) (*Profile, error) {
	user, err := s.store.Users.FindSelf(ctx, identity.UserID)
	if err != nil {
		return nil, fmt.Errorf("load current user: %w", err)
	}
	return s.profileOf(ctx, user)
}

// profileOf adds the permissions that the user has in their organization.
func (s *AuthService) profileOf(ctx context.Context, user *ent.User) (*Profile, error) {
	profile := &Profile{User: user, Permissions: []domain.Permission{}}

	switch {
	case user.TenantID == nil: // a Super Admin has no rights inside organizations
	case user.Role == domain.RoleOrgAdmin: // always has every permission
		for _, value := range domain.Permission("").Values() {
			profile.Permissions = append(profile.Permissions, domain.Permission(value))
		}
	default:
		permissions, err := s.store.Permissions.ForRole(ctx, *user.TenantID, user.Role)
		if err != nil {
			return nil, fmt.Errorf("load permissions: %w", err)
		}
		profile.Permissions = permissions
	}
	return profile, nil
}

// checkSecondFactor asks for, and checks, the code of the authenticator app. It runs
// only after the password was right.
func (s *AuthService) checkSecondFactor(ctx context.Context, user *ent.User, input LoginInput) error {
	if input.Code == "" {
		return apperror.New(http.StatusUnauthorized, "two_factor_required",
			"Enter the 6-digit code from your authenticator app.")
	}
	key := user.ID.String()
	if !s.codeLimit.Take(key) {
		return apperror.New(http.StatusTooManyRequests, "too_many_attempts",
			"Too many attempts. Please wait 15 minutes and try again.")
	}

	ok, err := useCode(ctx, s.store, s.secrets, user, input.Code)
	if err != nil {
		return err
	}
	if !ok {
		if err := s.store.Audit.Record(ctx, loginEntry(user, "auth.login_failed", input.IPAddress)); err != nil {
			return fmt.Errorf("record failed login: %w", err)
		}
		return apperror.New(http.StatusUnauthorized, "two_factor_invalid",
			"That code is not right or was already used. Wait for the next one.")
	}
	s.codeLimit.Reset(key)
	return nil
}

// canSignIn reports whether the user, and their organization, are active.
func canSignIn(user *ent.User) bool {
	if user.Status != domain.AccountActive {
		return false
	}
	if user.TenantID == nil {
		return true // a Super Admin has no organization
	}
	return user.Edges.Tenant != nil && user.Edges.Tenant.Status == domain.AccountActive
}

// loginEntry prepares the history entry for a login attempt.
func loginEntry(user *ent.User, action, ipAddress string) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: user.TenantID, Action: action,
		EntityType: "user", EntityID: &user.ID, IPAddress: ipAddress,
	}
}
