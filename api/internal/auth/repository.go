package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a user or session does not exist.
var ErrNotFound = errors.New("not found")

// Repository is the persistence contract for auth.
type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetUserByID(ctx context.Context, id string) (User, error)
	AssignRoleByName(ctx context.Context, userID, roleName string) error

	RecordFailedLogin(ctx context.Context, userID string, lockUntil *time.Time) error
	ResetFailedLogins(ctx context.Context, userID string) error

	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ip string, expiresAt time.Time) (string, error)
	GetActiveSessionUser(ctx context.Context, tokenHash string) (User, string, error) // returns user + session id
	RevokeSession(ctx context.Context, tokenHash string) error
	RevokeAllUserSessions(ctx context.Context, userID string) error

	GetUserRolesAndPermissions(ctx context.Context, userID string) (roles []string, perms []string, err error)
}

// PgRepository is the PostgreSQL-backed Repository.
type PgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) *PgRepository { return &PgRepository{db: db} }

func (r *PgRepository) CreateUser(ctx context.Context, email, hash string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2)
		 RETURNING id, email, password_hash, status, failed_logins, locked_until, created_at`,
		email, hash,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.FailedLogins, &u.LockedUntil, &u.CreatedAt)
	return u, err
}

func (r *PgRepository) GetUserByEmail(ctx context.Context, email string) (User, error) {
	return r.scanUser(ctx,
		`SELECT id, email, password_hash, status, failed_logins, locked_until, created_at
		 FROM users WHERE email = $1`, email)
}

func (r *PgRepository) GetUserByID(ctx context.Context, id string) (User, error) {
	return r.scanUser(ctx,
		`SELECT id, email, password_hash, status, failed_logins, locked_until, created_at
		 FROM users WHERE id = $1`, id)
}

func (r *PgRepository) scanUser(ctx context.Context, sql string, arg any) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, sql, arg).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.FailedLogins, &u.LockedUntil, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (r *PgRepository) AssignRoleByName(ctx context.Context, userID, roleName string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id)
		 SELECT $1, id FROM roles WHERE name = $2
		 ON CONFLICT DO NOTHING`, userID, roleName)
	return err
}

func (r *PgRepository) RecordFailedLogin(ctx context.Context, userID string, lockUntil *time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users
		 SET failed_logins = failed_logins + 1,
		     locked_until = $2,
		     status = CASE WHEN $2 IS NOT NULL THEN 'locked' ELSE status END
		 WHERE id = $1`, userID, lockUntil)
	return err
}

func (r *PgRepository) ResetFailedLogins(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET failed_logins = 0, locked_until = NULL,
		 status = CASE WHEN status = 'locked' THEN 'active' ELSE status END
		 WHERE id = $1`, userID)
	return err
}

func (r *PgRepository) CreateSession(ctx context.Context, userID, tokenHash, ua, ip string, expiresAt time.Time) (string, error) {
	var id string
	var ipArg any
	if ip != "" {
		ipArg = ip
	}
	err := r.db.QueryRow(ctx,
		`INSERT INTO sessions (user_id, token_hash, user_agent, ip, expires_at)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		userID, tokenHash, ua, ipArg, expiresAt,
	).Scan(&id)
	return id, err
}

func (r *PgRepository) GetActiveSessionUser(ctx context.Context, tokenHash string) (User, string, error) {
	var u User
	var sid string
	err := r.db.QueryRow(ctx,
		`SELECT s.id, u.id, u.email, u.password_hash, u.status, u.failed_logins, u.locked_until, u.created_at
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now()`,
		tokenHash,
	).Scan(&sid, &u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.FailedLogins, &u.LockedUntil, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", ErrNotFound
	}
	return u, sid, err
}

func (r *PgRepository) RevokeSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}

func (r *PgRepository) RevokeAllUserSessions(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

func (r *PgRepository) GetUserRolesAndPermissions(ctx context.Context, userID string) ([]string, []string, error) {
	roles, err := r.collect(ctx,
		`SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = $1`, userID)
	if err != nil {
		return nil, nil, err
	}
	perms, err := r.collect(ctx,
		`SELECT DISTINCT p.name
		 FROM user_roles ur
		 JOIN role_permissions rp ON rp.role_id = ur.role_id
		 JOIN permissions p ON p.id = rp.permission_id
		 WHERE ur.user_id = $1`, userID)
	if err != nil {
		return nil, nil, err
	}
	return roles, perms, nil
}

func (r *PgRepository) collect(ctx context.Context, sql, arg string) ([]string, error) {
	rows, err := r.db.Query(ctx, sql, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
