package services

// Two-factor sign-in for administrators. They choose to switch it on; from then on a
// stolen password is not enough to sign in.

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
)

// useCode checks a code against the user's secret and marks it as used.
func useCode(ctx context.Context, store *repositories.Store, secrets *security.SecretBox, user *ent.User, code string) (bool, error) {
	if user.TotpSecret == nil {
		return false, nil
	}
	secret, err := secrets.Open(*user.TotpSecret)
	if err != nil {
		return false, fmt.Errorf("read two-factor secret: %w", err)
	}
	step, ok := security.MatchTOTP(secret, code, time.Now())
	if !ok {
		return false, nil
	}
	fresh, err := store.Users.UseTOTPStep(ctx, user.ID, step)
	if err != nil {
		return false, fmt.Errorf("mark code as used: %w", err)
	}
	return fresh, nil
}

// TwoFactorSetup is what the user needs to add the account to an authenticator app.
type TwoFactorSetup struct{ Secret, URI string }

// SetupTwoFactor creates a secret. Nothing changes about signing in until the user
// proves with EnableTwoFactor that the app works.
func (s *AccountService) SetupTwoFactor(ctx context.Context, actor Actor, currentPassword string) (*TwoFactorSetup, error) {
	account, err := s.confirmPassword(ctx, actor, currentPassword)
	if err != nil {
		return nil, err
	}
	s.attempts.Reset(actor.UserID.String())
	if account.TotpEnabled {
		return nil, apperror.Conflict("Two-factor sign-in is already on.", nil)
	}
	secret := security.NewTOTPSecret()
	if err := s.store.Users.SetTOTPSecret(ctx, actor.UserID, s.secrets.Seal(secret)); err != nil {
		return nil, fmt.Errorf("save two-factor secret: %w", err)
	}
	return &TwoFactorSetup{Secret: secret, URI: security.TOTPURI(secret, account.Email)}, nil
}

// EnableTwoFactor switches it on after a correct code from the app.
func (s *AccountService) EnableTwoFactor(ctx context.Context, actor Actor, code string) error {
	key := actor.UserID.String()
	if !s.attempts.Take(key) {
		return tooManyAttempts()
	}
	account, err := s.store.Users.FindSelf(ctx, actor.UserID)
	if err != nil {
		return fmt.Errorf("load account: %w", err)
	}
	if account.TotpEnabled || account.TotpSecret == nil {
		return apperror.New(http.StatusConflict, "conflict", "Start the setup again.")
	}
	secret, err := s.secrets.Open(*account.TotpSecret)
	if err != nil {
		return fmt.Errorf("read two-factor secret: %w", err)
	}
	if _, ok := security.MatchTOTP(secret, code, time.Now()); !ok {
		return wrongCode()
	}
	s.attempts.Reset(key)
	return s.saveTwoFactor(ctx, actor, "auth.two_factor_enabled", (*repositories.UserRepository).EnableTOTP)
}

// DisableTwoFactor switches it off. It needs both factors.
func (s *AccountService) DisableTwoFactor(ctx context.Context, actor Actor, currentPassword, code string) error {
	account, err := s.confirmPassword(ctx, actor, currentPassword)
	if err != nil {
		return err
	}
	if !account.TotpEnabled {
		return apperror.Conflict("Two-factor sign-in is not on.", nil)
	}
	ok, err := useCode(ctx, s.store, s.secrets, account, code)
	if err != nil {
		return err
	}
	if !ok {
		return wrongCode()
	}
	s.attempts.Reset(actor.UserID.String())
	return s.saveTwoFactor(ctx, actor, "auth.two_factor_disabled", (*repositories.UserRepository).DisableTOTP)
}

// saveTwoFactor applies the change and records it in the history.
func (s *AccountService) saveTwoFactor(ctx context.Context, actor Actor, action string,
	change func(*repositories.UserRepository, context.Context, uuid.UUID) error,
) error {
	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := change(tx.Users, ctx, actor.UserID); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			TenantID: actor.TenantID, ActorID: &actor.UserID, Action: action,
			EntityType: "user", EntityID: &actor.UserID, IPAddress: actor.IPAddress,
		})
	})
	if err != nil {
		return fmt.Errorf("save two-factor setting: %w", err)
	}
	return nil
}

func wrongCode() error {
	return apperror.Validation(map[string]string{"code": "That code is not right. Wait for the next one."})
}
