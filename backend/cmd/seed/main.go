// Command seed fills an empty development database with sample data: a Super
// Admin and two organizations with their users. Two organizations are needed to show
// that tenants are isolated. No projects or tasks are created: enter those yourself.
//
//	go run ./cmd/seed
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/security"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	// Sample accounts share a known password, so they must never reach production.
	if cfg.AppEnv == config.EnvProduction {
		return errors.New("sample data is not allowed in production")
	}
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		return errors.New("SEED_PASSWORD is required, see .env.example")
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	client := database.NewEntClient(db)

	// Running the command twice must not create everything twice.
	exists, err := client.User.Query().Where(user.Email(superAdminEmail)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check existing data (did you run the migrations?): %w", err)
	}
	if exists {
		fmt.Println("sample data already exists, nothing to do")
		return nil
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return err
	}

	// One transaction: the database gets all the sample data or none of it.
	err = database.WithTx(ctx, client, func(tx *ent.Tx) error {
		if err := seedPlatform(ctx, tx, hash); err != nil {
			return err
		}
		for _, org := range sampleOrganizations() {
			if err := seedOrganization(ctx, tx, org, hash); err != nil {
				return fmt.Errorf("seed %s: %w", org.name, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	printAccounts()
	return nil
}

// printAccounts shows which users can log in. The password is not printed.
func printAccounts() {
	fmt.Println("Sample data created. Every account uses SEED_PASSWORD from backend/.env:")
	fmt.Printf("  %-16s %s\n", domain.RoleSuperAdmin, superAdminEmail)
	for _, org := range sampleOrganizations() {
		fmt.Println(" ", org.name)
		for _, person := range org.people {
			fmt.Printf("    %-16s %s\n", person.role, person.email)
		}
	}
}
