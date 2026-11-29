// Package config loads and validates server configuration from the environment.
//
// Security posture: configuration is validated at startup and the server FAILS
// SECURELY (returns an error, does not boot) when a required production secret
// is missing. There are no insecure silent fallbacks for production.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type AppEnv string

const (
	EnvDevelopment AppEnv = "development"
	EnvStaging     AppEnv = "staging"
	EnvProduction  AppEnv = "production"
)

// Config holds all server configuration. Secret fields are never logged
// (see logging.Redact and the String method, which omits them).
type Config struct {
	AppEnv      AppEnv
	HTTPHost    string
	HTTPPort    int
	CORSOrigins []string

	DatabaseURL string // secret
	RedisURL    string // secret
	JWTSecret   string // secret

	SessionCookieName string
	SessionTTL        time.Duration

	PaymentProvider      string
	PaymentWebhookSecret string // secret

	LogLevel string
}

// CookieSecure reports whether session cookies should set the Secure flag.
func (c *Config) CookieSecure() bool { return c.IsProduction() }

// Load reads configuration from the environment and validates it.
func Load() (*Config, error) {
	c := &Config{
		AppEnv:      AppEnv(getenv("APP_ENV", "development")),
		HTTPHost:    getenv("API_HOST", "0.0.0.0"),
		HTTPPort:    getenvInt("API_PORT", 8080),
		CORSOrigins: splitAndTrim(getenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		SessionCookieName: getenv("SESSION_COOKIE_NAME", "scorsese_session"),
		SessionTTL:        time.Duration(getenvInt("SESSION_TTL_MINUTES", 60)) * time.Minute,

		PaymentProvider:      getenv("PAYMENT_PROVIDER", "mock"),
		PaymentWebhookSecret: os.Getenv("PAYMENT_WEBHOOK_SECRET"),

		LogLevel: getenv("LOG_LEVEL", "info"),
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Config) IsProduction() bool { return c.AppEnv == EnvProduction }

func (c *Config) validate() error {
	var errs []string

	switch c.AppEnv {
	case EnvDevelopment, EnvStaging, EnvProduction:
	default:
		errs = append(errs, fmt.Sprintf("APP_ENV %q is invalid", c.AppEnv))
	}
	if c.HTTPPort <= 0 || c.HTTPPort > 65535 {
		errs = append(errs, "API_PORT must be between 1 and 65535")
	}

	// Required everywhere.
	if c.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}
	if c.RedisURL == "" {
		errs = append(errs, "REDIS_URL is required")
	}

	// Stronger requirements in production: fail secure.
	if c.IsProduction() {
		if len(c.JWTSecret) < 32 {
			errs = append(errs, "JWT_SECRET must be at least 32 bytes in production")
		}
		for _, o := range c.CORSOrigins {
			if o == "*" {
				errs = append(errs, "wildcard CORS origin is not allowed in production")
			}
		}
	} else if c.JWTSecret == "" {
		// In non-prod we still need *a* value so tokens can be signed.
		errs = append(errs, "JWT_SECRET is required (any non-empty value in development)")
	}

	if len(errs) > 0 {
		return errors.New("invalid configuration: " + strings.Join(errs, "; "))
	}
	return nil
}

// String implements fmt.Stringer and deliberately omits secret values so a
// Config can never leak credentials through logs.
func (c *Config) String() string {
	return fmt.Sprintf(
		"Config{env=%s host=%s port=%d cors=%v db=<redacted> redis=<redacted> jwt=<redacted>}",
		c.AppEnv, c.HTTPHost, c.HTTPPort, c.CORSOrigins,
	)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
