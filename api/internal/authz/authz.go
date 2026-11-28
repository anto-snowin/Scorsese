// Package authz carries the authenticated principal and enforces role-based
// access control. Enforcement is deny-by-default: a handler is reachable only
// if RequireAuth (and any RequirePermission) explicitly allow it.
package authz

import (
	"context"
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type ctxKey string

const principalKey ctxKey = "principal"

// Principal is the authenticated identity attached to a request.
type Principal struct {
	UserID      string
	Email       string
	Roles       []string
	Permissions map[string]struct{}
}

// Has reports whether the principal holds a permission (deny-by-default).
func (p *Principal) Has(permission string) bool {
	if p == nil {
		return false
	}
	_, ok := p.Permissions[permission]
	return ok
}

// Authenticator resolves a raw session token into a Principal.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (*Principal, error)
}

// Middleware builds RBAC middleware around an Authenticator and the session
// cookie name.
type Middleware struct {
	auth       Authenticator
	cookieName string
}

func NewMiddleware(a Authenticator, cookieName string) *Middleware {
	return &Middleware{auth: a, cookieName: cookieName}
}

// RequireAuth rejects unauthenticated requests with 401 and otherwise attaches
// the Principal to the context.
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerOrCookie(r, m.cookieName)
		principal, err := m.auth.Authenticate(r.Context(), token)
		if err != nil || principal == nil {
			httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required.")
			return
		}
		ctx := context.WithValue(r.Context(), principalKey, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePermission enforces that the authenticated principal holds a specific
// permission. MUST be chained after RequireAuth. Responds 403 on failure.
func (m *Middleware) RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFrom(r.Context())
			if p == nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required.")
				return
			}
			if !p.Has(permission) {
				httpx.Error(w, http.StatusForbidden, "forbidden", "You do not have permission to perform this action.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// PrincipalFrom returns the authenticated principal, or nil.
func PrincipalFrom(ctx context.Context) *Principal {
	if p, ok := ctx.Value(principalKey).(*Principal); ok {
		return p
	}
	return nil
}

func bearerOrCookie(r *http.Request, cookieName string) string {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		return c.Value
	}
	// Bearer is accepted for service/testing clients.
	const prefix = "Bearer "
	if h := r.Header.Get("Authorization"); len(h) > len(prefix) && h[:len(prefix)] == prefix {
		return h[len(prefix):]
	}
	return ""
}
