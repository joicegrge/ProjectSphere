package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// supportProjectLimit is the number of projects shown to support.
const supportProjectLimit = 20

// SupportService controls when a Super Admin may look into an organization:
//
//	Super Admin requests -> Organization Admin approves for some hours -> Super
//	Admin can read -> access expires, or either side ends it earlier.
type SupportService struct{ store *repositories.Store }

// NewSupportService creates the service.
func NewSupportService(store *repositories.Store) *SupportService {
	return &SupportService{store: store}
}

// SupportView is what a Super Admin sees during an approved access.
type SupportView struct {
	Grant                  *ent.SupportAccessGrant // with its tenant
	Users, Projects, Tasks int
	NewestProjects         []*ent.Project
}

// Request asks an organization for access.
func (s *SupportService) Request(ctx context.Context, actor Actor, tenantID uuid.UUID, reason string) error {
	tenant, err := s.store.Tenants.FindByID(ctx, tenantID)
	if ent.IsNotFound(err) {
		return apperror.NotFound("This organization does not exist.")
	}
	if err != nil {
		return fmt.Errorf("load organization: %w", err)
	}
	if tenant.Status != domain.AccountActive {
		return apperror.Conflict("This organization is inactive, so nobody could approve the request.", nil)
	}

	open, err := s.store.Support.HasOpen(ctx, tenantID, actor.UserID)
	if err != nil {
		return fmt.Errorf("check open requests: %w", err)
	}
	if open {
		return apperror.Conflict("You already have an open request or active access for this organization.", nil)
	}

	return s.store.InTx(ctx, func(tx *repositories.Store) error {
		grant, err := tx.Support.Create(ctx, tenantID, actor.UserID, strings.TrimSpace(reason))
		if err != nil {
			return fmt.Errorf("create support request: %w", err)
		}
		if err := notifySupportRequest(ctx, tx, actor, grant); err != nil {
			return fmt.Errorf("notify administrators: %w", err)
		}
		return tx.Audit.Record(ctx, supportEntry(actor, grant, "support.requested"))
	})
}

// notifySupportRequest tells the organization's administrators that somebody is
// waiting for their decision. Only they can approve or reject it.
func notifySupportRequest(ctx context.Context, tx *repositories.Store, actor Actor, grant *ent.SupportAccessGrant) error {
	adminIDs, err := tx.Users.ActiveAdminIDs(ctx, grant.TenantID)
	if err != nil {
		return err
	}
	recipients := make([]*uuid.UUID, len(adminIDs))
	for i := range adminIDs {
		recipients[i] = &adminIDs[i]
	}
	return notify(ctx, tx, grant.TenantID, actor.UserID, Alert{
		Type:       "support.requested",
		Title:      "Support access requested",
		Message:    "Platform support is waiting for you to approve or reject access.",
		EntityType: "support_access",
		EntityID:   grant.ID,
	}, recipients...)
}

// ListOwn returns the requests that the Super Admin made.
func (s *SupportService) ListOwn(ctx context.Context, actor Actor, paging repositories.Paging) (Page[*ent.SupportAccessGrant], error) {
	grants, total, err := s.store.Support.ListForRequester(ctx, actor.UserID, paging)
	if err != nil {
		return Page[*ent.SupportAccessGrant]{}, fmt.Errorf("list support requests: %w", err)
	}
	return Page[*ent.SupportAccessGrant]{Items: grants, Total: total}, nil
}

// ListForTenant returns the requests that an organization received.
func (s *SupportService) ListForTenant(ctx context.Context, tenantID uuid.UUID, paging repositories.Paging) (Page[*ent.SupportAccessGrant], error) {
	grants, total, err := s.store.Support.ListForTenant(ctx, tenantID, paging)
	if err != nil {
		return Page[*ent.SupportAccessGrant]{}, fmt.Errorf("list support requests: %w", err)
	}
	return Page[*ent.SupportAccessGrant]{Items: grants, Total: total}, nil
}

// Approve lets the organization's admin give access for a number of hours.
func (s *SupportService) Approve(ctx context.Context, actor Actor, tenantID, grantID uuid.UUID, hours int) error {
	return s.decide(ctx, actor, tenantID, grantID, "support.approved",
		func(tx *repositories.Store, _ *ent.SupportAccessGrant) (bool, error) {
			expiresAt := time.Now().Add(time.Duration(hours) * time.Hour)
			return tx.Support.Approve(ctx, grantID, tenantID, actor.UserID, expiresAt)
		})
}

// Reject lets the organization's admin refuse a request.
func (s *SupportService) Reject(ctx context.Context, actor Actor, tenantID, grantID uuid.UUID) error {
	return s.decide(ctx, actor, tenantID, grantID, "support.rejected",
		func(tx *repositories.Store, _ *ent.SupportAccessGrant) (bool, error) {
			return tx.Support.Close(ctx, grantID, tenantID, actor.UserID,
				domain.SupportPending, domain.SupportRejected)
		})
}

// Revoke lets the organization's admin end an approved access early.
func (s *SupportService) Revoke(ctx context.Context, actor Actor, tenantID, grantID uuid.UUID) error {
	return s.decide(ctx, actor, tenantID, grantID, "support.revoked",
		func(tx *repositories.Store, _ *ent.SupportAccessGrant) (bool, error) {
			return tx.Support.Close(ctx, grantID, tenantID, actor.UserID,
				domain.SupportApproved, domain.SupportRevoked)
		})
}

// decide runs one decision of the organization and records it in the history.
func (s *SupportService) decide(ctx context.Context, actor Actor, tenantID, grantID uuid.UUID, action string,
	change func(tx *repositories.Store, grant *ent.SupportAccessGrant) (bool, error),
) error {
	grant, err := s.store.Support.FindForTenant(ctx, grantID, tenantID)
	if err != nil {
		return supportLoadError(err)
	}
	return s.change(ctx, actor, grant, action,
		func(tx *repositories.Store, grant *ent.SupportAccessGrant) (bool, error) {
			changed, err := change(tx, grant)
			if err != nil || !changed {
				return changed, err
			}
			return true, notifySupportDecision(ctx, tx, actor, grant, action)
		})
}

// supportDecisions is what the Super Admin reads for each decision of an organization.
var supportDecisions = map[string]struct{ title, message string }{
	"support.approved": {"Support access approved", "%s approved your request."},
	"support.rejected": {"Support access rejected", "%s rejected your request."},
	"support.revoked":  {"Support access ended", "%s ended your access."},
}

// notifySupportDecision tells the Super Admin who asked for access how it went.
func notifySupportDecision(ctx context.Context, tx *repositories.Store, actor Actor, grant *ent.SupportAccessGrant, action string) error {
	tenant, err := tx.Tenants.FindByID(ctx, grant.TenantID)
	if err != nil {
		return fmt.Errorf("load organization: %w", err)
	}
	text := supportDecisions[action]
	return notify(ctx, tx, grant.TenantID, actor.UserID, Alert{
		Type:       action,
		Title:      text.title,
		Message:    fmt.Sprintf(text.message, tenant.Name),
		EntityType: "support_access",
		EntityID:   grant.ID,
	}, &grant.RequestedByID)
}

// End lets the Super Admin withdraw a request or finish an access.
func (s *SupportService) End(ctx context.Context, actor Actor, grantID uuid.UUID) error {
	grant, err := s.store.Support.FindForRequester(ctx, grantID, actor.UserID)
	if err != nil {
		return supportLoadError(err)
	}
	return s.change(ctx, actor, grant, "support.ended",
		func(tx *repositories.Store, grant *ent.SupportAccessGrant) (bool, error) {
			if grant.Status != domain.SupportPending && grant.Status != domain.SupportApproved {
				return false, nil
			}
			return tx.Support.Close(ctx, grant.ID, grant.TenantID, actor.UserID,
				grant.Status, domain.SupportRevoked)
		})
}

// change applies a status change together with its history entry.
func (s *SupportService) change(ctx context.Context, actor Actor, grant *ent.SupportAccessGrant, action string,
	apply func(tx *repositories.Store, grant *ent.SupportAccessGrant) (bool, error),
) error {
	return s.store.InTx(ctx, func(tx *repositories.Store) error {
		changed, err := apply(tx, grant)
		if err != nil {
			return fmt.Errorf("change support request: %w", err)
		}
		if !changed {
			return apperror.Conflict("This request was already changed. Please refresh the list.", nil)
		}
		return tx.Audit.Record(ctx, supportEntry(actor, grant, action))
	})
}

// View returns data of an organization to the Super Admin. The tenant ID comes from
// the approved request and not from the URL. Every view is written to the
// organization's history.
func (s *SupportService) View(ctx context.Context, actor Actor, grantID uuid.UUID) (*SupportView, error) {
	grant, err := s.store.Support.FindForRequester(ctx, grantID, actor.UserID)
	if err != nil {
		return nil, supportLoadError(err)
	}
	if SupportStatus(grant) != string(domain.SupportApproved) {
		return nil, apperror.Forbidden("This organization has not approved access, or the access has ended.")
	}

	// Record first: if the history cannot be written, nothing is shown.
	if err := s.store.Audit.Record(ctx, supportEntry(actor, grant, "support.viewed")); err != nil {
		return nil, fmt.Errorf("record support view: %w", err)
	}

	view := &SupportView{Grant: grant}
	if view.Users, err = s.store.Users.Count(ctx, grant.TenantID); err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}
	if view.Projects, err = s.store.Projects.Count(ctx, grant.TenantID); err != nil {
		return nil, fmt.Errorf("count projects: %w", err)
	}
	if view.Tasks, err = s.store.Projects.CountTasks(ctx, grant.TenantID); err != nil {
		return nil, fmt.Errorf("count tasks: %w", err)
	}
	if view.NewestProjects, err = s.store.Projects.Newest(ctx, grant.TenantID, supportProjectLimit); err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}
	return view, nil
}

// SupportStatus returns the real status of a request. An approved request whose
// time is over counts as "expired", without any job that changes the database.
func SupportStatus(grant *ent.SupportAccessGrant) string {
	if grant.Status == domain.SupportApproved && !grant.ExpiresAt.After(time.Now()) {
		return "expired"
	}
	return string(grant.Status)
}

func supportLoadError(err error) error {
	if ent.IsNotFound(err) {
		return apperror.NotFound("This request does not exist.")
	}
	return fmt.Errorf("load support request: %w", err)
}

// supportEntry prepares the history entry. It carries the tenant ID, so the
// organization sees everything that support did.
func supportEntry(actor Actor, grant *ent.SupportAccessGrant, action string) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &grant.TenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "support_access", EntityID: &grant.ID, IPAddress: actor.IPAddress,
	}
}
