package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/supportaccessgrant"
	"projectsphere/backend/internal/domain"
)

// SupportRepository stores the requests of Super Admins to view an organization.
type SupportRepository struct{ client *ent.Client }

// Create saves a new request that waits for a decision.
func (r *SupportRepository) Create(ctx context.Context, tenantID, requestedBy uuid.UUID, reason string) (*ent.SupportAccessGrant, error) {
	return r.client.SupportAccessGrant.Create().
		SetTenantID(tenantID).SetRequestedByID(requestedBy).SetReason(reason).
		Save(ctx)
}

// HasOpen reports whether the Super Admin already has a waiting request or a valid
// access for the organization.
func (r *SupportRepository) HasOpen(ctx context.Context, tenantID, requestedBy uuid.UUID) (bool, error) {
	return r.client.SupportAccessGrant.Query().Where(
		supportaccessgrant.TenantID(tenantID),
		supportaccessgrant.RequestedByID(requestedBy),
		supportaccessgrant.Or(
			supportaccessgrant.StatusEQ(domain.SupportPending),
			supportaccessgrant.And(
				supportaccessgrant.StatusEQ(domain.SupportApproved),
				supportaccessgrant.ExpiresAtGT(time.Now()),
			),
		),
	).Exist(ctx)
}

// ListForRequester returns the requests of one Super Admin, newest first.
func (r *SupportRepository) ListForRequester(ctx context.Context, userID uuid.UUID, paging Paging) ([]*ent.SupportAccessGrant, int, error) {
	return r.list(ctx, supportaccessgrant.RequestedByID(userID), paging)
}

// ListForTenant returns the requests for one organization, newest first.
func (r *SupportRepository) ListForTenant(ctx context.Context, tenantID uuid.UUID, paging Paging) ([]*ent.SupportAccessGrant, int, error) {
	return r.list(ctx, supportaccessgrant.TenantID(tenantID), paging)
}

func (r *SupportRepository) list(ctx context.Context, owner predicate.SupportAccessGrant, paging Paging) ([]*ent.SupportAccessGrant, int, error) {
	query := r.client.SupportAccessGrant.Query().Where(owner)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	grants, err := query.WithTenant().WithRequestedBy().
		Order(ent.Desc(supportaccessgrant.FieldCreatedAt), ent.Desc(supportaccessgrant.FieldID)).
		Offset(paging.offset()).Limit(paging.PageSize).
		All(ctx)
	return grants, total, err
}

// FindForRequester loads a request only if it belongs to this Super Admin.
func (r *SupportRepository) FindForRequester(ctx context.Context, id, userID uuid.UUID) (*ent.SupportAccessGrant, error) {
	return r.client.SupportAccessGrant.Query().
		Where(supportaccessgrant.ID(id), supportaccessgrant.RequestedByID(userID)).
		WithTenant().Only(ctx)
}

// FindForTenant loads a request only if it is about this organization.
func (r *SupportRepository) FindForTenant(ctx context.Context, id, tenantID uuid.UUID) (*ent.SupportAccessGrant, error) {
	return r.client.SupportAccessGrant.Query().
		Where(supportaccessgrant.ID(id), supportaccessgrant.TenantID(tenantID)).
		Only(ctx)
}

// Approve gives access until expiresAt. The change happens only while the request
// is still waiting. If someone else was faster, it returns false.
func (r *SupportRepository) Approve(ctx context.Context, id, tenantID, decidedBy uuid.UUID, expiresAt time.Time) (bool, error) {
	count, err := r.client.SupportAccessGrant.Update().
		Where(supportaccessgrant.ID(id), supportaccessgrant.TenantID(tenantID),
			supportaccessgrant.StatusEQ(domain.SupportPending)).
		SetStatus(domain.SupportApproved).
		SetDecidedByID(decidedBy).SetDecidedAt(time.Now()).SetExpiresAt(expiresAt).
		Save(ctx)
	return count > 0, err
}

// Close moves a request from one status to a final one, in the same safe way.
func (r *SupportRepository) Close(ctx context.Context, id, tenantID, decidedBy uuid.UUID, from, to domain.SupportAccessStatus) (bool, error) {
	count, err := r.client.SupportAccessGrant.Update().
		Where(supportaccessgrant.ID(id), supportaccessgrant.TenantID(tenantID),
			supportaccessgrant.StatusEQ(from)).
		SetStatus(to).
		SetDecidedByID(decidedBy).SetDecidedAt(time.Now()).
		Save(ctx)
	return count > 0, err
}
