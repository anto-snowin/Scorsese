package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/audit"
	"github.com/anto-snowin/scorsese/api/internal/authz"
	"github.com/anto-snowin/scorsese/api/internal/platform/password"
)

// Public, caller-safe errors. Login never distinguishes "no such user" from
// "wrong password" to avoid account enumeration.
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountLocked      = errors.New("account temporarily locked")
	ErrEmailTaken         = errors.New("email already registered")
	ErrWeakPassword       = errors.New("password does not meet requirements")
	ErrInvalidEmail       = errors.New("invalid email")
)

const (
	maxFailedLogins = 5
	lockoutDuration = 15 * time.Minute
	minPasswordLen  = 10
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Service holds auth business logic.
type Service struct {
	repo   Repository
	audit  *audit.Logger
	params password.Params
	ttl    time.Duration
	now    func() time.Time
}

func NewService(repo Repository, aud *audit.Logger, ttl time.Duration) *Service {
	return &Service{
		repo:   repo,
		audit:  aud,
		params: password.DefaultParams(),
		ttl:    ttl,
		now:    time.Now,
	}
}

// Register creates a customer account.
func (s *Service) Register(ctx context.Context, email, plain, ip string) (User, error) {
	email = normalizeEmail(email)
	if !emailRe.MatchString(email) {
		return User{}, ErrInvalidEmail
	}
	if !validPassword(plain) {
		return User{}, ErrWeakPassword
	}

	if _, err := s.repo.GetUserByEmail(ctx, email); err == nil {
		return User{}, ErrEmailTaken
	} else if !errors.Is(err, ErrNotFound) {
		return User{}, err
	}

	hash, err := password.Hash(plain, s.params)
	if err != nil {
		return User{}, err
	}
	u, err := s.repo.CreateUser(ctx, email, hash)
	if err != nil {
		return User{}, err
	}
	if err := s.repo.AssignRoleByName(ctx, u.ID, "customer"); err != nil {
		return User{}, err
	}
	s.audit.Record(ctx, &u.ID, "user.register", "user", u.ID, ip, nil)
	return u, nil
}

// Login verifies credentials and creates a session, returning the raw token.
func (s *Service) Login(ctx context.Context, email, plain, userAgent, ip string) (token string, u User, err error) {
	email = normalizeEmail(email)

	u, lookupErr := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(lookupErr, ErrNotFound) {
		// Perform a dummy hash to equalize timing against enumeration.
		_, _ = password.Hash(plain, s.params)
		return "", User{}, ErrInvalidCredentials
	} else if lookupErr != nil {
		return "", User{}, lookupErr
	}

	// Lockout check.
	if u.LockedUntil != nil && u.LockedUntil.After(s.now()) {
		s.audit.Record(ctx, &u.ID, "auth.login.locked", "user", u.ID, ip, nil)
		return "", User{}, ErrAccountLocked
	}
	if !u.IsActive() && (u.LockedUntil == nil || !u.LockedUntil.After(s.now())) && u.Status == "disabled" {
		return "", User{}, ErrInvalidCredentials
	}

	ok, verr := password.Verify(plain, u.PasswordHash)
	if verr != nil || !ok {
		s.handleFailedLogin(ctx, u, ip)
		return "", User{}, ErrInvalidCredentials
	}

	// Success: reset counters, mint session.
	_ = s.repo.ResetFailedLogins(ctx, u.ID)

	raw, err := newSessionToken()
	if err != nil {
		return "", User{}, err
	}
	expires := s.now().Add(s.ttl)
	if _, err := s.repo.CreateSession(ctx, u.ID, hashToken(raw), userAgent, ip, expires); err != nil {
		return "", User{}, err
	}
	s.audit.Record(ctx, &u.ID, "auth.login.success", "user", u.ID, ip, nil)
	return raw, u, nil
}

func (s *Service) handleFailedLogin(ctx context.Context, u User, ip string) {
	var lockUntil *time.Time
	if u.FailedLogins+1 >= maxFailedLogins {
		t := s.now().Add(lockoutDuration)
		lockUntil = &t
	}
	_ = s.repo.RecordFailedLogin(ctx, u.ID, lockUntil)
	s.audit.Record(ctx, &u.ID, "auth.login.failure", "user", u.ID, ip,
		map[string]any{"failed_logins": u.FailedLogins + 1})
}

// Authenticate resolves a session token to a Principal (with roles/permissions).
func (s *Service) Authenticate(ctx context.Context, token string) (*authz.Principal, error) {
	if token == "" {
		return nil, ErrNotFound
	}
	u, _, err := s.repo.GetActiveSessionUser(ctx, hashToken(token))
	if err != nil {
		return nil, err
	}
	if !u.IsActive() {
		return nil, ErrNotFound
	}
	roles, perms, err := s.repo.GetUserRolesAndPermissions(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	permSet := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		permSet[p] = struct{}{}
	}
	return &authz.Principal{UserID: u.ID, Email: u.Email, Roles: roles, Permissions: permSet}, nil
}

// Logout revokes the session for the given token.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.repo.RevokeSession(ctx, hashToken(token))
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// validPassword enforces a minimum strength: length plus at least one letter
// and one non-letter. Full policy (breach checks, etc.) is deferred.
func validPassword(p string) bool {
	if len(p) < minPasswordLen {
		return false
	}
	var hasLetter, hasOther bool
	for _, r := range p {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLetter = true
		default:
			hasOther = true
		}
	}
	return hasLetter && hasOther
}
