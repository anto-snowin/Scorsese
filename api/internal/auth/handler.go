package auth

import (
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/authz"
	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

// Handler exposes auth endpoints.
type Handler struct {
	svc          *Service
	cookieName   string
	cookieSecure bool
	ttl          time.Duration
}

func NewHandler(svc *Service, cookieName string, cookieSecure bool, ttl time.Duration) *Handler {
	return &Handler{svc: svc, cookieName: cookieName, cookieSecure: cookieSecure, ttl: ttl}
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

const maxBody = 1 << 16 // 64 KiB

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	u, err := h.svc.Register(r.Context(), in.Email, in.Password, clientIP(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailTaken):
			httpx.Error(w, http.StatusConflict, "email_taken", "That email is already registered.")
		case errors.Is(err, ErrWeakPassword):
			httpx.Error(w, http.StatusBadRequest, "weak_password", "Password must be at least 10 characters and mix letters with numbers or symbols.")
		case errors.Is(err, ErrInvalidEmail):
			httpx.Error(w, http.StatusBadRequest, "invalid_email", "Please provide a valid email address.")
		default:
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not complete registration.")
		}
		return
	}
	httpx.JSON(w, http.StatusCreated, userResponse{ID: u.ID, Email: u.Email})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	token, u, err := h.svc.Login(r.Context(), in.Email, in.Password, r.UserAgent(), clientIP(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrAccountLocked):
			httpx.Error(w, http.StatusTooManyRequests, "account_locked", "Too many failed attempts. Try again later.")
		default:
			// Invalid credentials and any other case return the same generic message.
			httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
		}
		return
	}
	h.setSessionCookie(w, token)
	httpx.JSON(w, http.StatusOK, userResponse{ID: u.ID, Email: u.Email})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(h.cookieName); err == nil {
		_ = h.svc.Logout(r.Context(), c.Value)
	}
	h.clearSessionCookie(w)
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

// Me returns the authenticated principal. Requires RequireAuth middleware.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	p := authz.PrincipalFrom(r.Context())
	if p == nil {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"id":    p.UserID,
		"email": p.Email,
		"roles": p.Roles,
	})
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.ttl.Seconds()),
	})
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// clientIP extracts a best-effort client IP (remote addr only; we do not trust
// X-Forwarded-* unless a trusted proxy is configured).
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
