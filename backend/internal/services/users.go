package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
)

// UserService lets an Organization Admin manage the people of their organization.
// Every method receives the tenant ID of the logged-in admin and uses it for each query.
type UserService struct{ store *repositories.Store }

// NewUserService creates the service.
func NewUserService(store *repositories.Store) *UserService {
	return &UserService{store: store}
}

// UserInput holds the fields of a user that an administrator may set.
type UserInput struct {
	FullName string
	Email    string
	Role     domain.Role
	JobTitle string
	Phone    string
	Password string // only used when creating a user
}

// List returns one page of the organization's users.
func (s *UserService) List(ctx context.Context, filter repositories.UserFilter) (Page[*ent.User], error) {
	filter.Search = strings.TrimSpace(filter.Search)
	users, total, err := s.store.Users.ListInTenant(ctx, filter)
	if err != nil {
		return Page[*ent.User]{}, fmt.Errorf("list users: %w", err)
	}
	return Page[*ent.User]{Items: users, Total: total}, nil
}

// Directory lists the active people of the organization, for choosing a manager, a
// member or an assignee. Everybody in the organization may use it, so it returns
// only what a picker needs: no email and no phone number.
func (s *UserService) Directory(ctx context.Context, tenantID uuid.UUID, search string, role domain.Role, limit int) ([]*ent.User, error) {
	people, err := s.store.Users.Directory(ctx, tenantID, strings.TrimSpace(search), role, limit)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	return people, nil
}

// Create adds a user to the organization. The organization is the admin's own, so
// nobody can add a user to another organization.
func (s *UserService) Create(ctx context.Context, actor Actor, tenantID uuid.UUID, input UserInput) (*ent.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if problem := domain.PasswordProblem(input.Password); problem != "" {
		return nil, apperror.Validation(map[string]string{"password": problem})
	}
	if taken, err := s.store.Users.EmailExists(ctx, email); err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	} else if taken {
		return nil, apperror.Conflict("Please check the highlighted fields.",
			map[string]string{"email": "This email already has an account."})
	}

	// Hashing is slow on purpose, so it happens before the transaction starts.
	hash, err := security.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	var created *ent.User
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		created, err = tx.Users.Create(ctx, repositories.NewUser{
			TenantID: tenantID, FullName: strings.TrimSpace(input.FullName),
			Email: email, PasswordHash: hash, Role: input.Role,
		})
		if err != nil {
			return err
		}
		// The optional details are saved by the same update that edits them later.
		if _, err = tx.Users.UpdateInTenant(ctx, tenantID, created.ID, repositories.UserChanges{
			FullName: created.FullName, Email: created.Email, Role: created.Role,
			JobTitle: strings.TrimSpace(input.JobTitle), Phone: strings.TrimSpace(input.Phone),
		}); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, userEntry(actor, tenantID, created.ID, "user.created",
			map[string]any{"role": string(input.Role)}))
	})
	if ent.IsConstraintError(err) { // two requests with the same email at the same moment
		return nil, apperror.Conflict("Please check the highlighted fields.",
			map[string]string{"email": "This email already has an account."})
	}
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return s.store.Users.FindInTenant(ctx, tenantID, created.ID)
}

// Update changes the details and the role of a user.
func (s *UserService) Update(ctx context.Context, actor Actor, tenantID, id uuid.UUID, input UserInput) (*ent.User, error) {
	existing, err := s.find(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	// An admin who could lower their own role might leave the organization without
	// any administrator. Another admin has to do it.
	if id == actor.UserID && input.Role != existing.Role {
		return nil, apperror.Conflict("You cannot change your own role. Ask another administrator.", nil)
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email != existing.Email {
		if taken, err := s.store.Users.EmailTakenByOther(ctx, email, id); err != nil {
			return nil, fmt.Errorf("check email: %w", err)
		} else if taken {
			return nil, apperror.Conflict("Please check the highlighted fields.",
				map[string]string{"email": "This email already has an account."})
		}
	}

	changes := repositories.UserChanges{
		FullName: strings.TrimSpace(input.FullName), Email: email, Role: input.Role,
		JobTitle: strings.TrimSpace(input.JobTitle), Phone: strings.TrimSpace(input.Phone),
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Users.UpdateInTenant(ctx, tenantID, id, changes); err != nil {
			return err
		}
		details := map[string]any{}
		if existing.Role != input.Role {
			details["role"] = map[string]string{"from": string(existing.Role), "to": string(input.Role)}
		}
		return tx.Audit.Record(ctx, userEntry(actor, tenantID, id, "user.updated", details))
	})
	if ent.IsConstraintError(err) {
		return nil, apperror.Conflict("Please check the highlighted fields.",
			map[string]string{"email": "This email already has an account."})
	}
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return s.store.Users.FindInTenant(ctx, tenantID, id)
}

// SetStatus activates or deactivates a user. A deactivated user is signed out at once.
func (s *UserService) SetStatus(ctx context.Context, actor Actor, tenantID, id uuid.UUID, status domain.AccountStatus) (*ent.User, error) {
	if _, err := s.find(ctx, tenantID, id); err != nil {
		return nil, err
	}
	if id == actor.UserID && status == domain.AccountInactive {
		return nil, apperror.Conflict("You cannot deactivate your own account.", nil)
	}

	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		changed, err := tx.Users.SetStatusInTenant(ctx, tenantID, id, status)
		if err != nil || !changed {
			return err // nothing changed, so there is nothing to record
		}
		action := "user.deactivated"
		if status == domain.AccountActive {
			action = "user.activated"
		}
		return tx.Audit.Record(ctx, userEntry(actor, tenantID, id, action, nil))
	})
	if err != nil {
		return nil, fmt.Errorf("change user status: %w", err)
	}
	return s.store.Users.FindInTenant(ctx, tenantID, id)
}

// ResetPassword sets a new temporary password for a user, who is signed out
// everywhere. The administrator tells the user the password in person.
func (s *UserService) ResetPassword(ctx context.Context, actor Actor, tenantID, id uuid.UUID, password string) error {
	if _, err := s.find(ctx, tenantID, id); err != nil {
		return err
	}
	if id == actor.UserID {
		return apperror.Conflict("Use “Change password” on your profile for your own password.", nil)
	}
	if problem := domain.PasswordProblem(password); problem != "" {
		return apperror.Validation(map[string]string{"password": problem})
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return err
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Users.SetPasswordInTenant(ctx, tenantID, id, hash); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, userEntry(actor, tenantID, id, "user.password_reset", nil))
	})
	if err != nil {
		return fmt.Errorf("reset password: %w", err)
	}
	return nil
}

// find loads a user of this organization. Another organization's user, or a user
// that does not exist, gives the same answer.
func (s *UserService) find(ctx context.Context, tenantID, id uuid.UUID) (*ent.User, error) {
	found, err := s.store.Users.FindInTenant(ctx, tenantID, id)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This user does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}
	return found, nil
}

// userEntry prepares the history entry for an action on a user.
func userEntry(actor Actor, tenantID, userID uuid.UUID, action string, details map[string]any) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "user", EntityID: &userID, Details: details, IPAddress: actor.IPAddress,
	}
}
