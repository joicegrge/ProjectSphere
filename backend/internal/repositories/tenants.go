package repositories

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/internal/domain"
)

// TenantRepository reads and writes organizations.
type TenantRepository struct{ client *ent.Client }

// NewTenant is the data of an organization that is being registered.
type NewTenant struct {
	Name, Code                              string
	ContactName, ContactEmail, ContactPhone string
}

// TenantFilter describes a page of the organization list.
type TenantFilter struct {
	Paging
	Search     string // part of the name, code or contact
	Status     domain.AccountStatus
	SortBy     string // a key of tenantSortColumns
	Descending bool
}

// tenantSortColumns lists the only columns that can be used for sorting. A column
// name from the request never reaches the SQL text.
var tenantSortColumns = map[string]string{
	"name":      tenant.FieldName,
	"status":    tenant.FieldStatus,
	"createdAt": tenant.FieldCreatedAt,
}

// FindByID loads one organization.
func (r *TenantRepository) FindByID(ctx context.Context, id uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Get(ctx, id)
}

// CountByStatus counts the organizations that have the given status.
func (r *TenantRepository) CountByStatus(ctx context.Context, status domain.AccountStatus) (int, error) {
	return r.client.Tenant.Query().Where(tenant.StatusEQ(status)).Count(ctx)
}

// CodeExists reports whether an organization already uses the code.
func (r *TenantRepository) CodeExists(ctx context.Context, code string) (bool, error) {
	return r.client.Tenant.Query().Where(tenant.Code(code)).Exist(ctx)
}

// Create saves a new, active organization.
func (r *TenantRepository) Create(ctx context.Context, data NewTenant) (*ent.Tenant, error) {
	return r.client.Tenant.Create().
		SetName(data.Name).
		SetCode(data.Code).
		SetContactName(data.ContactName).
		SetContactEmail(data.ContactEmail).
		SetContactPhone(data.ContactPhone).
		Save(ctx)
}

// TenantProfile holds the details of an organization that its administrator may edit.
// The code is not part of it, because it never changes.
type TenantProfile struct {
	Name, ContactName, ContactEmail, ContactPhone, Address, Website string
}

// UpdateProfile saves the details of an organization.
func (r *TenantRepository) UpdateProfile(ctx context.Context, id uuid.UUID, data TenantProfile) (*ent.Tenant, error) {
	return r.client.Tenant.UpdateOneID(id).
		SetName(data.Name).
		SetContactName(data.ContactName).
		SetContactEmail(data.ContactEmail).
		SetContactPhone(data.ContactPhone).
		SetAddress(data.Address).
		SetWebsite(data.Website).
		Save(ctx)
}

// SetStatus changes the status and reports whether it was different before.
func (r *TenantRepository) SetStatus(ctx context.Context, id uuid.UUID, status domain.AccountStatus) (bool, error) {
	changed, err := r.client.Tenant.Update().
		Where(tenant.ID(id), tenant.StatusNEQ(status)).
		SetStatus(status).
		Save(ctx)
	return changed > 0, err
}

// List returns one page of organizations and the total number of matches.
func (r *TenantRepository) List(ctx context.Context, filter TenantFilter) ([]*ent.Tenant, int, error) {
	query := r.client.Tenant.Query()
	if filter.Search != "" {
		query.Where(tenant.Or(
			tenant.NameContainsFold(filter.Search),
			tenant.CodeContainsFold(filter.Search),
			tenant.ContactNameContainsFold(filter.Search),
			tenant.ContactEmailContainsFold(filter.Search),
		))
	}
	if filter.Status != "" {
		query.Where(tenant.StatusEQ(filter.Status))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	tenants, err := query.
		Order(orderBy(tenantSortColumns, filter.SortBy, tenant.FieldCreatedAt, filter.Descending), tenant.ByID()).
		Offset(filter.offset()).Limit(filter.PageSize).
		All(ctx)
	return tenants, total, err
}

// orderBy translates a sort key into an ORDER BY. Unknown keys use the fallback.
func orderBy(columns map[string]string, key, fallback string, descending bool) func(*sql.Selector) {
	column, ok := columns[key]
	if !ok {
		column = fallback
	}
	if descending {
		return sql.OrderByField(column, sql.OrderDesc()).ToFunc()
	}
	return sql.OrderByField(column).ToFunc()
}
