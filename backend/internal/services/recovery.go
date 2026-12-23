package services

// Recovering a forgotten administrator password. Nobody else can set an
// administrator's password, because whoever sets it could sign in as them and read
// the organization's data. Instead the administrator creates a one-time code while
// signed in, keeps it safe, and uses it later.

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
)

func tooManyAttempts() error {
	return apperror.New(http.StatusTooManyRequests, "too_many_attempts",
		"Too many attempts. Please wait 15 minutes and try again.")
}

// confirmPassword checks the password of the signed-in user before a sensitive
// change. The caller resets the attempts once everything it checks was right.
func (s *AccountService) confirmPassword(ctx context.Context, actor Actor, password string) (*ent.User, error) {
	if !s.attempts.Take(actor.UserID.String()) {
		return nil, tooManyAttempts()
	}
	account, err := s.store.Users.FindSelf(ctx, actor.UserID)
	if err != nil {
		return nil, fmt.Errorf("load account: %w", err)
	}
	if !security.PasswordMatches(account.PasswordHash, password) {
		return nil, apperror.Validation(map[string]string{"currentPassword": "This is not your current password."})
	}
	return account, nil
}

// recoveryRoles are the roles that have nobody above them to reset a password.
var recoveryRoles = []domain.Role{domain.RoleSuperAdmin, domain.RoleOrgAdmin}

// CreateRecoveryCode makes a new code for the signed-in administrator. The current
// password is asked again, so an unattended screen is not enough. The code is
// returned once; only its hash is stored.
func (s *AccountService) CreateRecoveryCode(ctx context.Context, actor Actor, currentPassword string) (string, error) {
	if _, err := s.confirmPassword(ctx, actor, currentPassword); err != nil {
		return "", err
	}
	s.attempts.Reset(actor.UserID.String())

	code := security.NewRecoveryCode()
	hash, err := security.HashPassword(security.NormalizeRecoveryCode(code))
	if err != nil {
		return "", err
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.SetRecoveryCode(ctx, actor.UserID, hash); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			TenantID: actor.TenantID, ActorID: &actor.UserID, Action: "auth.recovery_code_created",
			EntityType: "user", EntityID: &actor.UserID, IPAddress: actor.IPAddress,
		})
	})
	if err != nil {
		return "", fmt.Errorf("save recovery code: %w", err)
	}
	return code, nil
}

// RecoveryInput is what somebody who forgot the password sends.
type RecoveryInput struct {
	Email       string
	Code        string
	NewPassword string
	IPAddress   string
}

// Recover sets a new password with a recovery code. It needs no login, so it is
// limited like the login, and every failure gives the same answer: it must not show
// which emails exist or which of them have a code.
func (s *AuthService) Recover(ctx context.Context, input RecoveryInput) error {
	if problem := domain.PasswordProblem(input.NewPassword); problem != "" {
		return apperror.Validation(map[string]string{"newPassword": problem})
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	accountKey := "recover|" + input.IPAddress + "|" + email
	if !s.addressLimit.Take(input.IPAddress) || !s.accountLimit.Take(accountKey) {
		return apperror.New(http.StatusTooManyRequests, "too_many_attempts",
			"Too many attempts. Please wait 15 minutes and try again.")
	}

	user, err := s.store.Users.FindByEmail(ctx, email)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("find user for recovery: %w", err)
	}
	usable := user != nil && user.RecoveryCodeHash != nil && slices.Contains(recoveryRoles, user.Role) && canSignIn(user)
	hash := s.unknownUserPW // checked too, so both cases take equally long
	if usable {
		hash = *user.RecoveryCodeHash
	}
	refused := apperror.Validation(map[string]string{"code": "This email and recovery code do not match."})
	if !security.PasswordMatches(hash, security.NormalizeRecoveryCode(input.Code)) || !usable {
		return refused
	}

	passwordHash, err := security.HashPassword(input.NewPassword)
	if err != nil {
		return err
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		used, err := tx.Users.UseRecoveryCode(ctx, user.ID, hash, passwordHash)
		if err != nil {
			return err
		}
		if !used {
			return refused
		}
		return tx.Audit.Record(ctx, loginEntry(user, "auth.password_recovered", input.IPAddress))
	})
	if err != nil {
		return err
	}
	s.accountLimit.Reset(accountKey)
	s.addressLimit.Refund(input.IPAddress)
	return nil
}
