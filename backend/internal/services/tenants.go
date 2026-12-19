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

// TenantService holds the rules for organizations.
type TenantService struct{ store *repositories.Store }

// NewTenantService creates the service.
func NewTenantService(store *repositories.Store) *TenantService {
	return &TenantService{store: store}
}

// TenantTotals is the number of organizations on the platform.
type TenantTotals struct{ Active, Inactive int }

// Registration is a new organization together with its first administrator.
type Registration struct {
	Name, Code, ContactPhone string
	AdminName, AdminEmail    string
	AdminPassword            string
}

// Current returns the organization of the logged-in user.
func (s *TenantService) Current(ctx context.Context, tenantID uuid.UUID) (*ent.Tenant, error) {
	tenant, err := s.store.Tenants.FindByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load organization: %w", err)
	}
	return tenant, nil
}

// UpdateCurrent saves the profile of the administrator's own organization.
func (s *TenantService) UpdateCurrent(ctx context.Context, actor Actor, tenantID uuid.UUID, data repositories.TenantProfile) (*ent.Tenant, error) {
	data.Name = strings.TrimSpace(data.Name)
	data.ContactName = strings.TrimSpace(data.ContactName)
	data.ContactEmail = strings.ToLower(strings.TrimSpace(data.ContactEmail))
	data.ContactPhone = strings.TrimSpace(data.ContactPhone)
	data.Address = strings.TrimSpace(data.Address)
	data.Website = strings.TrimSpace(data.Website)

	var tenant *ent.Tenant
	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		if tenant, err = tx.Tenants.UpdateProfile(ctx, tenantID, data); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, tenantEntry(actor, tenantID, "organization.updated"))
	})
	if err != nil {
		return nil, fmt.Errorf("update organization: %w", err)
	}
	return tenant, nil
}

// Totals counts the organizations for the Super Admin. It returns only numbers and
// reads no business data of any organization.
func (s *TenantService) Totals(ctx context.Context) (TenantTotals, error) {
	active, err := s.store.Tenants.CountByStatus(ctx, domain.AccountActive)
	if err != nil {
		return TenantTotals{}, fmt.Errorf("count active organizations: %w", err)
	}
	inactive, err := s.store.Tenants.CountByStatus(ctx, domain.AccountInactive)
	if err != nil {
		return TenantTotals{}, fmt.Errorf("count inactive organizations: %w", err)
	}
	return TenantTotals{Active: active, Inactive: inactive}, nil
}

// List returns one page of the organizations.
func (s *TenantService) List(ctx context.Context, filter repositories.TenantFilter) (Page[*ent.Tenant], error) {
	filter.Search = strings.TrimSpace(filter.Search)
	tenants, total, err := s.store.Tenants.List(ctx, filter)
	if err != nil {
		return Page[*ent.Tenant]{}, fmt.Errorf("list organizations: %w", err)
	}
	return Page[*ent.Tenant]{Items: tenants, Total: total}, nil
}

// Register creates an organization, its standard permissions and its first
// administrator. The administrator is also the contact person.
func (s *TenantService) Register(ctx context.Context, actor Actor, data Registration) (*ent.Tenant, error) {
	email := strings.ToLower(strings.TrimSpace(data.AdminEmail))

	// 1. Check everything that could be wrong, so the form shows all problems at once.
	if problem := domain.PasswordProblem(data.AdminPassword); problem != "" {
		return nil, apperror.Validation(map[string]string{"adminPassword": problem})
	}
	taken := map[string]string{}
	if exists, err := s.store.Tenants.CodeExists(ctx, data.Code); err != nil {
		return nil, fmt.Errorf("check code: %w", err)
	} else if exists {
		taken["code"] = "Another organization already uses this code."
	}
	if exists, err := s.store.Users.EmailExists(ctx, email); err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	} else if exists {
		taken["adminEmail"] = "This email already has an account."
	}
	if len(taken) > 0 {
		return nil, apperror.Conflict("Please check the highlighted fields.", taken)
	}

	// Hashing is slow on purpose, so it happens before the transaction starts.
	hash, err := security.HashPassword(data.AdminPassword)
	if err != nil {
		return nil, err
	}

	// 2. Save everything together. An organization without an administrator would
	// be useless, so a failure in any step undoes all of them.
	var tenant *ent.Tenant
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		tenant, err = tx.Tenants.Create(ctx, repositories.NewTenant{
			Name: strings.TrimSpace(data.Name), Code: data.Code,
			ContactName: strings.TrimSpace(data.AdminName), ContactEmail: email,
			ContactPhone: strings.TrimSpace(data.ContactPhone),
		})
		if err != nil {
			return err
		}
		if err := tx.Permissions.CreateDefaults(ctx, tenant.ID); err != nil {
			return err
		}
		_, err = tx.Users.Create(ctx, repositories.NewUser{
			TenantID: tenant.ID, FullName: strings.TrimSpace(data.AdminName),
			Email: email, PasswordHash: hash, Role: domain.RoleOrgAdmin,
		})
		if err != nil {
			return err
		}
		return tx.Audit.Record(ctx, tenantEntry(actor, tenant.ID, "tenant.created"))
	})
	// Two requests at the same moment can both pass the checks above. Then the
	// unique rules of the database stop the second one.
	if ent.IsConstraintError(err) {
		return nil, apperror.Conflict("The code or email was just taken. Please choose another one.", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("register organization: %w", err)
	}
	return tenant, nil
}

// SetStatus activates or deactivates an organization. Its members lose access at
// once, because every request checks the status of the organization.
func (s *TenantService) SetStatus(ctx context.Context, actor Actor, id uuid.UUID, status domain.AccountStatus) (*ent.Tenant, error) {
	var tenant *ent.Tenant
	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		changed, err := tx.Tenants.SetStatus(ctx, id, status)
		if err != nil {
			return err
		}
		if tenant, err = tx.Tenants.FindByID(ctx, id); err != nil {
			return err
		}
		if !changed {
			return nil // nothing happened, so there is nothing to record
		}
		action := "tenant.deactivated"
		if status == domain.AccountActive {
			action = "tenant.activated"
		}
		return tx.Audit.Record(ctx, tenantEntry(actor, id, action))
	})
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This organization does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("change organization status: %w", err)
	}
	return tenant, nil
}

// tenantEntry prepares the history entry for an action on an organization.
func tenantEntry(actor Actor, tenantID uuid.UUID, action string) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "tenant", EntityID: &tenantID, IPAddress: actor.IPAddress,
	}
}
