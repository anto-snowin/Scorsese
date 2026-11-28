// Package admin exposes protected administrative endpoints. Every route is
// guarded server-side by authz.RequirePermission; the frontend guard is only a
// usability layer and is never the security boundary.
package admin

import (
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }

// Stats returns operational counts. Requires permission admin:read.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	stats := map[string]int64{}
	for key, query := range map[string]string{
		"users":    "SELECT count(*) FROM users",
		"sessions": "SELECT count(*) FROM sessions WHERE revoked_at IS NULL AND expires_at > now()",
	} {
		var n int64
		if err := h.db.QueryRow(ctx, query).Scan(&n); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load stats.")
			return
		}
		stats[key] = n
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"stats": stats})
}

// Users lists users (id, email, status). Requires permission user:manage.
func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(r.Context(),
		`SELECT id, email, status, created_at FROM users ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load users.")
		return
	}
	defer rows.Close()

	type userRow struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
	}
	out := []userRow{}
	for rows.Next() {
		var u userRow
		var created any
		if err := rows.Scan(&u.ID, &u.Email, &u.Status, &created); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not read users.")
			return
		}
		u.CreatedAt = toString(created)
		out = append(out, u)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"users": out})
}

// AuditLogs lists recent audit entries. Requires permission audit:read.
func (h *Handler) AuditLogs(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(r.Context(),
		`SELECT action, resource_type, resource_id, created_at
		 FROM audit_logs ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load audit logs.")
		return
	}
	defer rows.Close()

	type logRow struct {
		Action       string `json:"action"`
		ResourceType string `json:"resource_type"`
		ResourceID   string `json:"resource_id"`
		CreatedAt    string `json:"created_at"`
	}
	out := []logRow{}
	for rows.Next() {
		var l logRow
		var created any
		if err := rows.Scan(&l.Action, &l.ResourceType, &l.ResourceID, &created); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not read audit logs.")
			return
		}
		l.CreatedAt = toString(created)
		out = append(out, l)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"audit_logs": out})
}

func toString(v any) string {
	if t, ok := v.(interface{ String() string }); ok {
		return t.String()
	}
	return ""
}
