package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
)

// AccountService is for the logged-in user's own account: details and password.
// It works for every role, including the Super Admin.
type AccountService struct {
	store *repositories.Store
	// A stolen token must not make it possible to guess the current password.
	attempts *security.AttemptLimiter
	secrets  *security.SecretBox
}

// NewAccountService creates the service.
func NewAccountService(store *repositories.Store, secrets *security.SecretBox) *AccountService {
	return &AccountService{
		store:    store,
		secrets:  secrets,
		attempts: security.NewAttemptLimiter(maxAttemptsPerAccount, attemptWindow),
	}
}

// OwnProfile holds the details every user may change about themselves. The email and
// the role are not part of it: those are decided by an administrator.
type OwnProfile struct{ FullName, JobTitle, Phone string }

// UpdateProfile saves the user's own details.
func (s *AccountService) UpdateProfile(ctx context.Context, actor Actor, profile OwnProfile) error {
	err := s.store.Users.UpdateOwnProfile(ctx, actor.UserID,
		strings.TrimSpace(profile.FullName), strings.TrimSpace(profile.JobTitle), strings.TrimSpace(profile.Phone))
	if err != nil {
		return fmt.Errorf("update own profile: %w", err)
	}
	return nil
}

// ChangePassword replaces the password after checking the current one. All sessions of
// the user end, so the user has to sign in again.
func (s *AccountService) ChangePassword(ctx context.Context, actor Actor, current, next string) error {
	key := actor.UserID.String()
	if !s.attempts.Take(key) {
		return apperror.New(http.StatusTooManyRequests, "too_many_attempts",
			"Too many attempts. Please wait 15 minutes and try again.")
	}

	account, err := s.store.Users.FindSelf(ctx, actor.UserID)
	if err != nil {
		return fmt.Errorf("load account: %w", err)
	}
	if !security.PasswordMatches(account.PasswordHash, current) {
		return apperror.Validation(map[string]string{"currentPassword": "This is not your current password."})
	}
	s.attempts.Reset(key)

	if problem := domain.PasswordProblem(next); problem != "" {
		return apperror.Validation(map[string]string{"newPassword": problem})
	}
	if current == next {
		return apperror.Validation(map[string]string{"newPassword": "Choose a password that is different from the current one."})
	}

	hash, err := security.HashPassword(next)
	if err != nil {
		return err
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.SetOwnPassword(ctx, actor.UserID, hash); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			TenantID: actor.TenantID, ActorID: &actor.UserID, Action: "auth.password_changed",
			EntityType: "user", EntityID: &actor.UserID, IPAddress: actor.IPAddress,
		})
	})
	if err != nil {
		return fmt.Errorf("change password: %w", err)
	}
	return nil
}
