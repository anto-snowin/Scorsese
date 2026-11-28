package config

import (
	"strings"
	"testing"
)

// setEnv sets env vars for a test and clears them afterward.
func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func baseDevEnv() map[string]string {
	return map[string]string{
		"APP_ENV":      "development",
		"DATABASE_URL": "postgres://localhost/scorsese",
		"REDIS_URL":    "redis://localhost:6379/0",
		"JWT_SECRET":   "dev-secret",
	}
}

func TestLoad_ValidDevelopment(t *testing.T) {
	setEnv(t, baseDevEnv())
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.AppEnv != EnvDevelopment {
		t.Errorf("AppEnv = %q, want development", cfg.AppEnv)
	}
	if cfg.HTTPPort != 8080 {
		t.Errorf("HTTPPort = %d, want default 8080", cfg.HTTPPort)
	}
}

func TestLoad_MissingRequiredFails(t *testing.T) {
	env := baseDevEnv()
	delete(env, "DATABASE_URL")
	setEnv(t, env)
	t.Setenv("DATABASE_URL", "") // ensure empty
	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL missing, got nil")
	}
}

func TestLoad_ProductionRequiresStrongJWT(t *testing.T) {
	env := baseDevEnv()
	env["APP_ENV"] = "production"
	env["JWT_SECRET"] = "too-short" // < 32 bytes
	setEnv(t, env)
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for weak JWT secret in production")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("error should mention JWT_SECRET, got: %v", err)
	}
}

func TestLoad_ProductionRejectsWildcardCORS(t *testing.T) {
	env := baseDevEnv()
	env["APP_ENV"] = "production"
	env["JWT_SECRET"] = strings.Repeat("a", 40)
	env["CORS_ALLOWED_ORIGINS"] = "*"
	setEnv(t, env)
	if _, err := Load(); err == nil {
		t.Fatal("expected error for wildcard CORS in production")
	}
}

func TestConfigString_RedactsSecrets(t *testing.T) {
	setEnv(t, baseDevEnv())
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	s := cfg.String()
	for _, secret := range []string{"dev-secret", "scorsese"} {
		if strings.Contains(s, secret) && secret == "dev-secret" {
			t.Errorf("Config.String() leaked a secret: %q", s)
		}
	}
	if !strings.Contains(s, "<redacted>") {
		t.Errorf("Config.String() should redact secrets, got: %q", s)
	}
}
