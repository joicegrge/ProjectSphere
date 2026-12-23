package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/domain"
)

// Every method in this file that takes a tenant ID filters by it, including the
// updates. A user of another organization is therefore never found, and never changed.

// UserFilter describes a page of the user list of one organization.
type UserFilter struct {
	Paging
	TenantID   uuid.UUID
	Search     string // part of the name, email or job title
	Role       domain.Role
	Status     domain.AccountStatus
	SortBy     string // a key of userSortColumns
	Descending bool
}

// userSortColumns lists the only columns that can be used for sorting.
var userSortColumns = map[string]string{
	"name":      user.FieldFullName,
	"email":     user.FieldEmail,
	"role":      user.FieldRole,
	"status":    user.FieldStatus,
	"createdAt": user.FieldCreatedAt,
}

// UserChanges are the fields an administrator may change on a user.
type UserChanges struct {
	FullName string
	Email    string // must be lowercase
	Role     domain.Role
	JobTitle string
	Phone    string
}

// ListInTenant returns one page of the organization's users and the total number
// of matches.
func (r *UserRepository) ListInTenant(ctx context.Context, filter UserFilter) ([]*ent.User, int, error) {
	query := r.client.User.Query().Where(user.TenantID(filter.TenantID))
	if filter.Search != "" {
		query.Where(user.Or(
			user.FullNameContainsFold(filter.Search),
			user.EmailContainsFold(filter.Search),
			user.JobTitleContainsFold(filter.Search),
		))
	}
	if filter.Role != "" {
		query.Where(user.RoleEQ(filter.Role))
	}
	if filter.Status != "" {
		query.Where(user.StatusEQ(filter.Status))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	users, err := query.
		Order(orderBy(userSortColumns, filter.SortBy, user.FieldCreatedAt, filter.Descending), user.ByID()).
		Offset(filter.offset()).Limit(filter.PageSize).
		All(ctx)
	return users, total, err
}

// Directory returns active users of the organization for the pickers of managers,
// members and assignees, ordered by name.
func (r *UserRepository) Directory(ctx context.Context, tenantID uuid.UUID, search string, role domain.Role, limit int) ([]*ent.User, error) {
	query := r.client.User.Query().Where(user.TenantID(tenantID), user.StatusEQ(domain.AccountActive))
	if search != "" {
		query.Where(user.Or(user.FullNameContainsFold(search), user.JobTitleContainsFold(search)))
	}
	if role != "" {
		query.Where(user.RoleEQ(role))
	}
	return query.Order(user.ByFullName(), user.ByID()).Limit(limit).All(ctx)
}

// ActiveAdminIDs returns the administrators of the organization who can sign in.
func (r *UserRepository) ActiveAdminIDs(ctx context.Context, tenantID uuid.UUID) ([]uuid.UUID, error) {
	return r.client.User.Query().
		Where(user.TenantID(tenantID), user.RoleEQ(domain.RoleOrgAdmin), user.StatusEQ(domain.AccountActive)).
		IDs(ctx)
}

// SetRecoveryCode stores the hash of the user's own recovery code, replacing an older one.
func (r *UserRepository) SetRecoveryCode(ctx context.Context, id uuid.UUID, hash string) error {
	return r.client.User.UpdateOneID(id).SetRecoveryCodeHash(hash).Exec(ctx)
}

// UseRecoveryCode sets the new password, removes the code and ends every session. The
// condition on the old hash makes sure that a code works only once, even when two
// requests arrive together. It reports whether this request was the one.
func (r *UserRepository) UseRecoveryCode(ctx context.Context, id uuid.UUID, codeHash, passwordHash string) (bool, error) {
	changed, err := r.client.User.Update().
		Where(user.ID(id), user.RecoveryCodeHash(codeHash)).
		SetPasswordHash(passwordHash).ClearRecoveryCodeHash().AddTokenVersion(1).
		SetTotpEnabled(false).ClearTotpSecret().
		Save(ctx)
	return changed == 1, err
}

// SetTOTPSecret stores a new, not yet confirmed, two-factor secret.
func (r *UserRepository) SetTOTPSecret(ctx context.Context, id uuid.UUID, sealed string) error {
	return r.client.User.UpdateOneID(id).SetTotpSecret(sealed).SetTotpEnabled(false).Exec(ctx)
}

// EnableTOTP switches two-factor sign-in on and ends every session.
func (r *UserRepository) EnableTOTP(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).SetTotpEnabled(true).AddTokenVersion(1).Exec(ctx)
}

// DisableTOTP switches two-factor sign-in off, forgets the secret and ends every session.
func (r *UserRepository) DisableTOTP(ctx context.Context, id uuid.UUID) error {
	return r.client.User.UpdateOneID(id).
		SetTotpEnabled(false).ClearTotpSecret().AddTokenVersion(1).Exec(ctx)
}

// UseTOTPStep marks a code as used. It reports false for a code that was used before.
func (r *UserRepository) UseTOTPStep(ctx context.Context, id uuid.UUID, step int64) (bool, error) {
	changed, err := r.client.User.Update().
		Where(user.ID(id), user.TotpLastStepLT(step)).
		SetTotpLastStep(step).
		Save(ctx)
	return changed == 1, err
}

// FindInTenant loads a user only if they belong to the organization.
func (r *UserRepository) FindInTenant(ctx context.Context, tenantID, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().Where(user.ID(id), user.TenantID(tenantID)).Only(ctx)
}

// EmailTakenByOther reports whether somebody else already uses the email.
func (r *UserRepository) EmailTakenByOther(ctx context.Context, email string, except uuid.UUID) (bool, error) {
	return r.client.User.Query().Where(user.Email(email), user.IDNEQ(except)).Exist(ctx)
}

// UpdateInTenant saves the changes and reports whether the user was found.
func (r *UserRepository) UpdateInTenant(ctx context.Context, tenantID, id uuid.UUID, changes UserChanges) (bool, error) {
	count, err := r.client.User.Update().
		Where(user.ID(id), user.TenantID(tenantID)).
		SetFullName(changes.FullName).
		SetEmail(changes.Email).
		SetRole(changes.Role).
		SetJobTitle(changes.JobTitle).
		SetPhone(changes.Phone).
		Save(ctx)
	return count > 0, err
}

// SetStatusInTenant changes the status and reports whether it was different before.
// Deactivating also ends all sessions of the user, even before their tokens expire.
func (r *UserRepository) SetStatusInTenant(ctx context.Context, tenantID, id uuid.UUID, status domain.AccountStatus) (bool, error) {
	update := r.client.User.Update().
		Where(user.ID(id), user.TenantID(tenantID), user.StatusNEQ(status)).
		SetStatus(status)
	if status == domain.AccountInactive {
		update.AddTokenVersion(1)
	}
	count, err := update.Save(ctx)
	return count > 0, err
}

// SetPasswordInTenant replaces the password hash and ends all sessions of the user.
func (r *UserRepository) SetPasswordInTenant(ctx context.Context, tenantID, id uuid.UUID, hash string) (bool, error) {
	count, err := r.client.User.Update().
		Where(user.ID(id), user.TenantID(tenantID)).
		SetPasswordHash(hash).
		SetTotpEnabled(false).ClearTotpSecret().
		AddTokenVersion(1).
		Save(ctx)
	return count > 0, err
}

// --- Own account. These take the ID of the logged-in user, never one from a request. ---

// UpdateOwnProfile saves the details that every user may change about themselves.
func (r *UserRepository) UpdateOwnProfile(ctx context.Context, id uuid.UUID, fullName, jobTitle, phone string) error {
	return r.client.User.UpdateOneID(id).
		SetFullName(fullName).SetJobTitle(jobTitle).SetPhone(phone).
		Exec(ctx)
}

// SetOwnPassword replaces the password hash and ends all sessions of the user.
func (r *UserRepository) SetOwnPassword(ctx context.Context, id uuid.UUID, hash string) error {
	return r.client.User.UpdateOneID(id).SetPasswordHash(hash).AddTokenVersion(1).Exec(ctx)
}
