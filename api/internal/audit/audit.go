// Package audit records security-relevant events to an append-only log.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Logger writes audit entries.
type Logger struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

func New(db *pgxpool.Pool, log *slog.Logger) *Logger {
	return &Logger{db: db, log: log}
}

// Record appends an audit entry. A nil actor is allowed (e.g. failed login for
// an unknown user). Failures to write are logged but never block the request.
func (l *Logger) Record(ctx context.Context, actorUserID *string, action, resourceType, resourceID, ip string, metadata map[string]any) {
	meta, _ := json.Marshal(metadata)
	if meta == nil {
		meta = []byte("{}")
	}
	var ipArg any
	if ip != "" {
		ipArg = ip
	}
	_, err := l.db.Exec(ctx,
		`INSERT INTO audit_logs (actor_user_id, action, resource_type, resource_id, metadata, ip)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		actorUserID, action, resourceType, resourceID, meta, ipArg,
	)
	if err != nil {
		l.log.Error("audit write failed", "action", action, "error", err)
	}
}
