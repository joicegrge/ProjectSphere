package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/internal/domain"
)

// TenantRepository reads and writes organizations.
type TenantRepository struct{ client *ent.Client }

// FindByID loads one organization.
func (r *TenantRepository) FindByID(ctx context.Context, id uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Get(ctx, id)
}

// CountByStatus counts the organizations that have the given status.
func (r *TenantRepository) CountByStatus(ctx context.Context, status domain.AccountStatus) (int, error) {
	return r.client.Tenant.Query().Where(tenant.StatusEQ(status)).Count(ctx)
}
