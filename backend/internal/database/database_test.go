package database_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/testdb"
)

// fixture is the small set of valid records that the tests build on.
type fixture struct {
	client  *ent.Client
	tenant  *ent.Tenant
	manager *ent.User
	project *ent.Project
	task    *ent.Task
}

// newFixture creates one tenant with a manager, a project and a task.
func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	client := database.NewEntClient(testdb.New(t))

	f := fixture{client: client}
	f.tenant = client.Tenant.Create().SetName("Acme").SetCode("acme").
		SetContactName("Anita").SetContactEmail("a@acme.test").SaveX(ctx)
	f.manager = client.User.Create().SetTenantID(f.tenant.ID).SetFullName("Rahul").
		SetEmail("rahul@acme.test").SetPasswordHash("hash").
		SetRole(domain.RoleProjectManager).SaveX(ctx)
	f.project = client.Project.Create().SetTenantID(f.tenant.ID).SetName("Portal").
		SetStartDate(time.Now()).SetManagerID(f.manager.ID).SaveX(ctx)
	f.task = client.Task.Create().SetTenantID(f.tenant.ID).SetProjectID(f.project.ID).
		SetTitle("Design").SetCreatedByID(f.manager.ID).SaveX(ctx)
	return f
}

// TestDatabaseRejectsInvalidData proves that PostgreSQL protects the data even if
// the application code has a bug. Each case must break the named rule.
func TestDatabaseRejectsInvalidData(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	newUser := func(email string, role domain.Role) *ent.UserCreate {
		return f.client.User.Create().SetFullName("X").SetEmail(email).
			SetPasswordHash("hash").SetRole(role)
	}
	yesterday := time.Now().AddDate(0, 0, -1)

	tests := []struct {
		name string
		rule string
		save func() error
	}{
		{"tenant code is unique", "tenants_code_key", func() error {
			return f.client.Tenant.Create().SetName("Copy").SetCode("acme").
				SetContactName("X").SetContactEmail("x@x.test").Exec(ctx)
		}},
		{"email is unique on the platform", "users_email_key", func() error {
			return newUser(f.manager.Email, domain.RoleSuperAdmin).Exec(ctx)
		}},
		{"email is lowercase", "users_email_lowercase", func() error {
			return newUser("Rahul@acme.test", domain.RoleSuperAdmin).Exec(ctx)
		}},
		{"tenant user needs a tenant", "users_tenant_matches_role", func() error {
			return newUser("lost@acme.test", domain.RoleTeamMember).Exec(ctx)
		}},
		{"super admin cannot have a tenant", "users_tenant_matches_role", func() error {
			return newUser("root@acme.test", domain.RoleSuperAdmin).SetTenantID(f.tenant.ID).Exec(ctx)
		}},
		{"project cannot end before it starts", "projects_dates_in_order", func() error {
			return f.project.Update().SetEndDate(yesterday).Exec(ctx)
		}},
		{"manager must exist", "projects_users_manager", func() error {
			return f.project.Update().SetManagerID(uuid.New()).Exec(ctx)
		}},
		{"done task needs a completion time", "tasks_completed_at_matches_status", func() error {
			return f.task.Update().SetStatus(domain.TaskDone).Exec(ctx)
		}},
		{"org admin permissions are fixed", "role_permissions_role_configurable", func() error {
			return f.client.RolePermission.Create().SetTenantID(f.tenant.ID).
				SetRole(domain.RoleOrgAdmin).SetPermission(domain.PermAuditView).Exec(ctx)
		}},
		{"support access needs an approver and an end", "support_access_approval_complete", func() error {
			return f.client.SupportAccessGrant.Create().SetTenantID(f.tenant.ID).
				SetRequestedByID(f.manager.ID).SetReason("Help").
				SetStatus(domain.SupportApproved).Exec(ctx)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.save()
			if err == nil {
				t.Fatal("the database accepted invalid data")
			}
			if !strings.Contains(err.Error(), tt.rule) {
				t.Errorf("failed for another reason: got %v, want rule %s", err, tt.rule)
			}
		})
	}
}

// TestMemberCannotJoinTwice checks the unique pair of project and user.
func TestMemberCannotJoinTwice(t *testing.T) {
	f := newFixture(t)
	join := func() error {
		return f.client.ProjectMember.Create().SetTenantID(f.tenant.ID).
			SetProjectID(f.project.ID).SetUserID(f.manager.ID).Exec(context.Background())
	}

	if err := join(); err != nil {
		t.Fatal(err)
	}
	if err := join(); !ent.IsConstraintError(err) {
		t.Errorf("want a constraint error, got %v", err)
	}
}

// TestDeletingProjectRemovesItsContent checks the cascade, and that users stay.
func TestDeletingProjectRemovesItsContent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.client.Comment.Create().SetTenantID(f.tenant.ID).SetTaskID(f.task.ID).
		SetAuthorID(f.manager.ID).SetBody("Hello").ExecX(ctx)

	if err := f.client.Project.DeleteOne(f.project).Exec(ctx); err != nil {
		t.Fatal(err)
	}

	if n := f.client.Task.Query().CountX(ctx); n != 0 {
		t.Errorf("%d tasks remain", n)
	}
	if n := f.client.Comment.Query().CountX(ctx); n != 0 {
		t.Errorf("%d comments remain", n)
	}
	if n := f.client.User.Query().CountX(ctx); n != 1 {
		t.Errorf("users = %d, want 1", n)
	}
}

// TestWithTx checks that a failed transaction leaves nothing behind.
func TestWithTx(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	rename := func(result error) error {
		return database.WithTx(ctx, f.client, func(tx *ent.Tx) error {
			tx.Tenant.UpdateOneID(f.tenant.ID).SetName("Renamed").ExecX(ctx)
			return result
		})
	}
	name := func() string { return f.client.Tenant.GetX(ctx, f.tenant.ID).Name }

	failure := errors.New("later step failed")
	if err := rename(failure); !errors.Is(err, failure) {
		t.Fatalf("got %v, want the original error", err)
	}
	if name() != "Acme" {
		t.Error("the change was saved although the transaction failed")
	}

	if err := rename(nil); err != nil {
		t.Fatal(err)
	}
	if name() != "Renamed" {
		t.Error("the change was not saved")
	}
}

// TestMigrationsCanBeUndone runs every migration down and up again.
func TestMigrationsCanBeUndone(t *testing.T) {
	ctx := context.Background()
	migrator, err := database.NewMigrator(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
