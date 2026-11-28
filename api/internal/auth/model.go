package auth

import "time"

// User is an application account.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Status       string
	FailedLogins int
	LockedUntil  *time.Time
	CreatedAt    time.Time
}

func (u User) IsActive() bool { return u.Status == "active" }

// Session is a server-side, revocable session. Only the token hash is stored.
type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	RevokedAt *time.Time
}
