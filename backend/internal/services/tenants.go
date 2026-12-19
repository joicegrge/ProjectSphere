package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// TenantService holds the rules for organizations.
type TenantService struct{ store *repositories.Store }

// NewTenantService creates the service.
func NewTenantService(store *repositories.Store) *TenantService {
	return &TenantService{store: store}
}

// TenantTotals is the number of organizations on the platform.
type TenantTotals struct{ Active, Inactive int }

// Current returns the organization of the logged-in user.
func (s *TenantService) Current(ctx context.Context, tenantID uuid.UUID) (*ent.Tenant, error) {
	tenant, err := s.store.Tenants.FindByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load organization: %w", err)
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
