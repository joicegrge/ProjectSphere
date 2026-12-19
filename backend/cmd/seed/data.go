package main

import (
	"context"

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
	}
	person struct {
		name, email, jobTitle string
		role                  domain.Role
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
		},
		{
			name: "Globex Solutions", code: "globex", contact: "David Thomas",
			people: []person{
				{"David Thomas", "admin@globex.test", "Director", domain.RoleOrgAdmin},
				{"Sara Khan", "manager@globex.test", "Delivery Manager", domain.RoleProjectManager},
				{"Nikhil Roy", "nikhil@globex.test", "QA Engineer", domain.RoleTeamMember},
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

// seedOrganization creates one tenant with its permissions and people. Business data,
// such as projects and tasks, is left for the user to enter.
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

	for _, p := range org.people {
		err := tx.User.Create().
			SetTenantID(tenant.ID).SetFullName(p.name).SetEmail(p.email).
			SetJobTitle(p.jobTitle).SetRole(p.role).SetPasswordHash(passwordHash).
			Exec(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
