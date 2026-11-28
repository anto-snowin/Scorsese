package auth_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/audit"
	"github.com/anto-snowin/scorsese/api/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Integration tests run only when TEST_DATABASE_URL is set (a migrated DB).
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newSvc(t *testing.T, pool *pgxpool.Pool) *auth.Service {
	repo := auth.NewPgRepository(pool)
	aud := audit.New(pool, newTestLogger())
	return auth.NewService(repo, aud, time.Hour)
}

func uniqueEmail() string { return fmt.Sprintf("it_%d@example.com", time.Now().UnixNano()) }

func TestRegisterLoginAuthenticate(t *testing.T) {
	pool := testPool(t)
	svc := newSvc(t, pool)
	ctx := context.Background()
	email := uniqueEmail()

	if _, err := svc.Register(ctx, email, "Str0ng!password", "127.0.0.1"); err != nil {
		t.Fatalf("register: %v", err)
	}

	// Duplicate registration must fail.
	if _, err := svc.Register(ctx, email, "Str0ng!password", "127.0.0.1"); err == nil {
		t.Fatal("expected duplicate registration to fail")
	}

	token, _, err := svc.Login(ctx, email, "Str0ng!password", "ua", "127.0.0.1")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if token == "" {
		t.Fatal("expected a session token")
	}

	p, err := svc.Authenticate(ctx, token)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	// New customer must NOT hold any admin permission (deny-by-default).
	if p.Has("admin:read") {
		t.Error("customer should not have admin:read")
	}
	if len(p.Roles) == 0 || p.Roles[0] != "customer" {
		t.Errorf("expected customer role, got %v", p.Roles)
	}

	// Logout revokes the session.
	if err := svc.Logout(ctx, token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Authenticate(ctx, token); err == nil {
		t.Error("authenticate should fail after logout")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	pool := testPool(t)
	svc := newSvc(t, pool)
	ctx := context.Background()
	email := uniqueEmail()
	if _, err := svc.Register(ctx, email, "Str0ng!password", ""); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, _, err := svc.Login(ctx, email, "wrong-password-xx", "ua", ""); err == nil {
		t.Fatal("expected login failure with wrong password")
	}
}

func TestRBAC_RoleGrantsPermission(t *testing.T) {
	pool := testPool(t)
	svc := newSvc(t, pool)
	repo := auth.NewPgRepository(pool)
	ctx := context.Background()
	email := uniqueEmail()

	u, err := svc.Register(ctx, email, "Str0ng!password", "")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	// Grant venue_admin and verify the permission appears.
	if err := repo.AssignRoleByName(ctx, u.ID, "venue_admin"); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	token, _, err := svc.Login(ctx, email, "Str0ng!password", "ua", "")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	p, err := svc.Authenticate(ctx, token)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if !p.Has("venue:create") {
		t.Error("venue_admin should have venue:create permission")
	}
	if p.Has("user:manage") {
		t.Error("venue_admin must NOT have user:manage (super_admin only)")
	}
}
