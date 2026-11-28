// Command adminctl provisions administrator accounts through a controlled,
// operator-run process. There is NO public admin registration and NO hardcoded
// admin credential: the password is supplied via the ADMIN_PASSWORD environment
// variable (never via a flag, to keep it out of the process list and shell
// history), and the account is created server-side with Argon2id hashing.
//
// Usage:
//
//	DATABASE_URL=... ADMIN_PASSWORD=... go run ./cmd/adminctl -email a@b.com -role super_admin
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/auth"
	"github.com/anto-snowin/scorsese/api/internal/platform/password"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "adminctl: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "administrator email")
	role := flag.String("role", "venue_admin", "role: super_admin or venue_admin")
	flag.Parse()

	if *email == "" {
		return fmt.Errorf("-email is required")
	}
	if *role != "super_admin" && *role != "venue_admin" {
		return fmt.Errorf("-role must be super_admin or venue_admin")
	}
	pw := os.Getenv("ADMIN_PASSWORD")
	if len(pw) < 12 {
		return fmt.Errorf("ADMIN_PASSWORD env var must be set and at least 12 characters")
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL env var is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	repo := auth.NewPgRepository(pool)
	normEmail := strings.ToLower(strings.TrimSpace(*email))

	// If the user already exists, just (idempotently) grant the role.
	if existing, err := repo.GetUserByEmail(ctx, normEmail); err == nil {
		if err := repo.AssignRoleByName(ctx, existing.ID, *role); err != nil {
			return fmt.Errorf("assign role: %w", err)
		}
		fmt.Printf("existing user %s granted role %s\n", normEmail, *role)
		return nil
	} else if !errors.Is(err, auth.ErrNotFound) {
		return fmt.Errorf("lookup: %w", err)
	}

	hash, err := password.Hash(pw, password.DefaultParams())
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}
	u, err := repo.CreateUser(ctx, normEmail, hash)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	if err := repo.AssignRoleByName(ctx, u.ID, *role); err != nil {
		return fmt.Errorf("assign role: %w", err)
	}
	fmt.Printf("provisioned admin %s with role %s (id=%s)\n", normEmail, *role, u.ID)
	return nil
}
