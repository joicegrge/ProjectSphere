package main

import (
	"context"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
)

// ".test" addresses are reserved for testing and can never receive real email.
const superAdminEmail = "superadmin@projectsphere.test"

// The types below describe the sample data. seedOrganization saves it.
type (
	organization struct {
		name, code, contact string
		people              []person
		projects            []project
	}
	person struct {
		name, email, jobTitle string
		role                  domain.Role
	}
	project struct {
		name, description string
		status            domain.ProjectStatus
		priority          domain.Priority
		startDay, endDay  int // days from today, negative is in the past
		manager           string
		members           []string
		tasks             []task
	}
	task struct {
		title    string
		status   domain.TaskStatus
		priority domain.Priority
		dueDay   int
		assignee string // empty means nobody is assigned yet
		comment  string // optional first comment, written by the manager
	}
)

// sampleOrganizations returns the two demo tenants.
func sampleOrganizations() []organization {
	return []organization{
		{
			name: "Acme Technologies", code: "acme", contact: "Anita Rao",
			people: []person{
				{"Anita Rao", "admin@acme.test", "Operations Head", domain.RoleOrgAdmin},
				{"Rahul Menon", "manager@acme.test", "Project Manager", domain.RoleProjectManager},
				{"Priya Nair", "priya@acme.test", "Frontend Developer", domain.RoleTeamMember},
				{"Arjun Das", "arjun@acme.test", "Backend Developer", domain.RoleTeamMember},
			},
			projects: []project{
				{
					name: "Customer Portal", description: "Self-service portal for customers.",
					status: domain.ProjectActive, priority: domain.PriorityHigh,
					startDay: -30, endDay: 30,
					manager: "manager@acme.test", members: []string{"priya@acme.test", "arjun@acme.test"},
					tasks: []task{
						{"Design the login screen", domain.TaskDone, domain.PriorityHigh, -12, "priya@acme.test", "Looks good, approved."},
						{"Build the account API", domain.TaskInProgress, domain.PriorityHigh, -2, "arjun@acme.test", "Please share an update today."},
						{"Create the profile page", domain.TaskInReview, domain.PriorityMedium, 3, "priya@acme.test", ""},
						{"Write the user guide", domain.TaskTodo, domain.PriorityLow, 14, "", ""},
					},
				},
				{
					name: "Mobile App", description: "Companion app for field staff.",
					status: domain.ProjectPlanning, priority: domain.PriorityMedium,
					startDay: 7, endDay: 90,
					manager: "manager@acme.test", members: []string{"priya@acme.test"},
					tasks: []task{
						{"Collect the requirements", domain.TaskTodo, domain.PriorityUrgent, 5, "priya@acme.test", ""},
					},
				},
			},
		},
		{
			name: "Globex Solutions", code: "globex", contact: "David Thomas",
			people: []person{
				{"David Thomas", "admin@globex.test", "Director", domain.RoleOrgAdmin},
				{"Sara Khan", "manager@globex.test", "Delivery Manager", domain.RoleProjectManager},
				{"Nikhil Roy", "nikhil@globex.test", "QA Engineer", domain.RoleTeamMember},
			},
			projects: []project{
				{
					name: "Warehouse Automation", description: "Track stock with barcode scanners.",
					status: domain.ProjectActive, priority: domain.PriorityUrgent,
					startDay: -15, endDay: 45,
					manager: "manager@globex.test", members: []string{"nikhil@globex.test"},
					tasks: []task{
						{"Test the scanner integration", domain.TaskInProgress, domain.PriorityUrgent, -1, "nikhil@globex.test", "Use the new scanner model."},
						{"Prepare the rollout plan", domain.TaskTodo, domain.PriorityMedium, 10, "", ""},
					},
				},
			},
		},
	}
}

// seedPlatform creates the Super Admin and the platform settings.
func seedPlatform(ctx context.Context, tx *ent.Tx, passwordHash string) error {
	err := tx.User.Create().
		SetFullName("Platform Admin").SetEmail(superAdminEmail).
		SetPasswordHash(passwordHash).SetRole(domain.RoleSuperAdmin).
		Exec(ctx)
	if err != nil {
		return err
	}

	return tx.PlatformSetting.CreateBulk(
		tx.PlatformSetting.Create().SetKey(domain.SettingSupportEmail).SetValue("support@projectsphere.test").
			SetDescription("Address shown on the login page"),
		tx.PlatformSetting.Create().SetKey(domain.SettingMaxUploadMB).SetValue("10").
			SetDescription("Largest allowed file upload, in megabytes"),
		tx.PlatformSetting.Create().SetKey(domain.SettingSessionHours).SetValue("8").
			SetDescription("Length of a login without \"Remember me\", in hours"),
	).Exec(ctx)
}

// seedOrganization creates one tenant with its permissions, people and projects.
func seedOrganization(ctx context.Context, tx *ent.Tx, org organization, passwordHash string) error {
	tenant, err := tx.Tenant.Create().
		SetName(org.name).SetCode(org.code).
		SetContactName(org.contact).SetContactEmail(org.people[0].email).
		Save(ctx)
	if err != nil {
		return err
	}

	for role, permissions := range domain.DefaultPermissions() {
		for _, permission := range permissions {
			err := tx.RolePermission.Create().
				SetTenantID(tenant.ID).SetRole(role).SetPermission(permission).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	// Remember each new user's ID by email, so that projects can refer to them.
	userIDs := make(map[string]uuid.UUID, len(org.people))
	for _, p := range org.people {
		created, err := tx.User.Create().
			SetTenantID(tenant.ID).SetFullName(p.name).SetEmail(p.email).
			SetJobTitle(p.jobTitle).SetRole(p.role).SetPasswordHash(passwordHash).
			Save(ctx)
		if err != nil {
			return err
		}
		userIDs[p.email] = created.ID
	}

	for _, p := range org.projects {
		if err := seedProject(ctx, tx, tenant.ID, p, userIDs); err != nil {
			return err
		}
	}
	return nil
}

// seedProject creates one project with its members, tasks and comments.
func seedProject(ctx context.Context, tx *ent.Tx, tenantID uuid.UUID, p project, userIDs map[string]uuid.UUID) error {
	managerID := userIDs[p.manager]

	created, err := tx.Project.Create().
		SetTenantID(tenantID).SetName(p.name).SetDescription(p.description).
		SetStatus(p.status).SetPriority(p.priority).
		SetStartDate(daysFromToday(p.startDay)).SetEndDate(daysFromToday(p.endDay)).
		SetManagerID(managerID).
		Save(ctx)
	if err != nil {
		return err
	}

	for _, email := range p.members {
		err := tx.ProjectMember.Create().
			SetTenantID(tenantID).SetProjectID(created.ID).SetUserID(userIDs[email]).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	for _, t := range p.tasks {
		builder := tx.Task.Create().
			SetTenantID(tenantID).SetProjectID(created.ID).SetTitle(t.title).
			SetStatus(t.status).SetPriority(t.priority).
			SetDueDate(daysFromToday(t.dueDay)).SetCreatedByID(managerID)
		if t.assignee != "" {
			builder.SetAssigneeID(userIDs[t.assignee])
		}
		if t.status == domain.TaskDone {
			builder.SetCompletedAt(daysFromToday(t.dueDay))
		}
		savedTask, err := builder.Save(ctx)
		if err != nil {
			return err
		}

		if t.comment == "" {
			continue
		}
		err = tx.Comment.Create().
			SetTenantID(tenantID).SetTaskID(savedTask.ID).SetAuthorID(managerID).
			SetBody(t.comment).
			Exec(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

// daysFromToday returns the date that is n days from now.
func daysFromToday(n int) time.Time { return time.Now().AddDate(0, 0, n) }
