package bookings

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSeatUnavailable = errors.New("one or more seats are not available")
	ErrNotFound        = errors.New("not found")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidState    = errors.New("invalid state")
	ErrHoldInvalid     = errors.New("hold is missing, expired, or not yours")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// CreateHolds locks the requested seats, verifies they are available, marks
// them held, and records holds — all in one transaction. The FOR UPDATE lock
// means concurrent hold attempts on the same seat serialize; the second sees
// the seat is no longer available and fails. This is the core of double-booking
// prevention.
func (r *Repository) CreateHolds(ctx context.Context, userID string, seatIDs []string, ttl time.Duration) ([]Hold, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lock rows in a deterministic order (by id) to avoid deadlocks.
	rows, err := tx.Query(ctx,
		`SELECT id, status FROM event_seats
		 WHERE id = ANY($1) ORDER BY id FOR UPDATE`, seatIDs)
	if err != nil {
		return nil, err
	}
	locked := map[string]string{}
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			rows.Close()
			return nil, err
		}
		locked[id] = status
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Every requested seat must exist and be available.
	if len(locked) != len(seatIDs) {
		return nil, ErrNotFound
	}
	for _, id := range seatIDs {
		if locked[id] != "available" {
			return nil, ErrSeatUnavailable
		}
	}

	if _, err := tx.Exec(ctx,
		`UPDATE event_seats SET status = 'held', version = version + 1
		 WHERE id = ANY($1)`, seatIDs); err != nil {
		return nil, err
	}

	expires := time.Now().Add(ttl)
	holds := make([]Hold, 0, len(seatIDs))
	for _, id := range seatIDs {
		var holdID string
		if err := tx.QueryRow(ctx,
			`INSERT INTO seat_holds (event_seat_id, user_id, expires_at)
			 VALUES ($1, $2, $3) RETURNING id`, id, userID, expires,
		).Scan(&holdID); err != nil {
			return nil, err
		}
		holds = append(holds, Hold{ID: holdID, EventSeatID: id, ExpiresAt: expires})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return holds, nil
}

// ReleaseHold frees a user's active hold and returns the seat to available.
func (r *Repository) ReleaseHold(ctx context.Context, holdID, userID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var seatID, status, ownerID string
	err = tx.QueryRow(ctx,
		`SELECT event_seat_id, status, user_id FROM seat_holds WHERE id = $1 FOR UPDATE`, holdID,
	).Scan(&seatID, &status, &ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}
	if status != "active" {
		return nil // already released/expired/converted — idempotent
	}

	if _, err := tx.Exec(ctx, `UPDATE seat_holds SET status = 'released' WHERE id = $1`, holdID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE event_seats SET status = 'available', version = version + 1
		 WHERE id = $1 AND status = 'held'`, seatID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// FindBookingByIdempotencyKey returns an existing booking for a key, if any.
func (r *Repository) FindBookingByIdempotencyKey(ctx context.Context, userID, key string) (Booking, bool, error) {
	if key == "" {
		return Booking{}, false, nil
	}
	var b Booking
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, status, total_cents, currency, created_at, expires_at
		 FROM bookings WHERE idempotency_key = $1 AND user_id = $2`, key, userID,
	).Scan(&b.ID, &b.UserID, &b.Status, &b.TotalCents, &b.Currency, &b.CreatedAt, &b.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, false, nil
	}
	if err != nil {
		return Booking{}, false, err
	}
	return b, true, nil
}

// CreateBooking converts a user's active holds into a pending_payment booking.
func (r *Repository) CreateBooking(ctx context.Context, userID, idempotencyKey string, holdIDs []string, bookingTTL time.Duration) (Booking, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lock the holds + seats together; verify ownership, activeness, expiry.
	rows, err := tx.Query(ctx,
		`SELECT h.id, h.event_seat_id, es.price_cents, es.currency, es.status
		 FROM seat_holds h
		 JOIN event_seats es ON es.id = h.event_seat_id
		 WHERE h.id = ANY($1) AND h.user_id = $2
		   AND h.status = 'active' AND h.expires_at > now()
		 ORDER BY h.event_seat_id
		 FOR UPDATE OF es, h`, holdIDs, userID)
	if err != nil {
		return Booking{}, err
	}
	type line struct {
		holdID, seatID, currency string
		price                    int
	}
	var lines []line
	currency := "INR"
	total := 0
	for rows.Next() {
		var l line
		var status string
		if err := rows.Scan(&l.holdID, &l.seatID, &l.price, &l.currency, &status); err != nil {
			rows.Close()
			return Booking{}, err
		}
		if status != "held" {
			rows.Close()
			return Booking{}, ErrSeatUnavailable
		}
		currency = l.currency
		total += l.price
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Booking{}, err
	}
	if len(lines) != len(holdIDs) || len(lines) == 0 {
		return Booking{}, ErrHoldInvalid
	}

	expires := time.Now().Add(bookingTTL)
	var b Booking
	var keyArg any
	if idempotencyKey != "" {
		keyArg = idempotencyKey
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO bookings (user_id, status, total_cents, currency, idempotency_key, expires_at)
		 VALUES ($1, 'pending_payment', $2, $3, $4, $5)
		 RETURNING id, user_id, status, total_cents, currency, created_at, expires_at`,
		userID, total, currency, keyArg, expires,
	).Scan(&b.ID, &b.UserID, &b.Status, &b.TotalCents, &b.Currency, &b.CreatedAt, &b.ExpiresAt)
	if err != nil {
		return Booking{}, err
	}

	for _, l := range lines {
		if _, err := tx.Exec(ctx,
			`INSERT INTO booking_items (booking_id, event_seat_id, price_cents)
			 VALUES ($1, $2, $3)`, b.ID, l.seatID, l.price); err != nil {
			return Booking{}, err
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE seat_holds SET status = 'converted' WHERE id = ANY($1)`, holdIDs); err != nil {
		return Booking{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Booking{}, err
	}
	return b, nil
}

// BookingPayable loads a booking for payment (owner-checked) with its seat ids.
func (r *Repository) BookingPayable(ctx context.Context, bookingID, userID string) (Booking, []string, error) {
	var b Booking
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, status, total_cents, currency, created_at, expires_at
		 FROM bookings WHERE id = $1`, bookingID,
	).Scan(&b.ID, &b.UserID, &b.Status, &b.TotalCents, &b.Currency, &b.CreatedAt, &b.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, nil, ErrNotFound
	}
	if err != nil {
		return Booking{}, nil, err
	}
	if b.UserID != userID {
		return Booking{}, nil, ErrForbidden
	}
	rows, err := r.db.Query(ctx, `SELECT event_seat_id FROM booking_items WHERE booking_id = $1`, bookingID)
	if err != nil {
		return Booking{}, nil, err
	}
	defer rows.Close()
	var seatIDs []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return Booking{}, nil, err
		}
		seatIDs = append(seatIDs, s)
	}
	return b, seatIDs, rows.Err()
}

// FindSucceededPayment returns a prior successful payment for an idempotency key.
func (r *Repository) FindSucceededPayment(ctx context.Context, key string) (string, bool, error) {
	if key == "" {
		return "", false, nil
	}
	var bookingID string
	err := r.db.QueryRow(ctx,
		`SELECT booking_id FROM payments WHERE idempotency_key = $1 AND status = 'succeeded'`, key,
	).Scan(&bookingID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return bookingID, err == nil, err
}

// ConfirmPayment records a successful payment, marks seats booked, confirms the
// booking, and issues tickets — atomically.
func (r *Repository) ConfirmPayment(ctx context.Context, bookingID, idempotencyKey, provider, providerRef, raw string, amount int, currency string, seatIDs []string) ([]Ticket, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var keyArg any
	if idempotencyKey != "" {
		keyArg = idempotencyKey
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO payments (booking_id, provider, provider_ref, amount_cents, currency, status, idempotency_key, raw_status)
		 VALUES ($1,$2,$3,$4,$5,'succeeded',$6,$7)`,
		bookingID, provider, providerRef, amount, currency, keyArg, raw); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE event_seats SET status = 'booked', version = version + 1 WHERE id = ANY($1)`, seatIDs); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE bookings SET status = 'confirmed' WHERE id = $1`, bookingID); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, `SELECT id FROM booking_items WHERE booking_id = $1`, bookingID)
	if err != nil {
		return nil, err
	}
	var itemIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		itemIDs = append(itemIDs, id)
	}
	rows.Close()

	var tickets []Ticket
	for _, itemID := range itemIDs {
		token, err := newToken()
		if err != nil {
			return nil, err
		}
		var tk Ticket
		if err := tx.QueryRow(ctx,
			`INSERT INTO tickets (booking_item_id, qr_token) VALUES ($1, $2)
			 RETURNING id, booking_item_id, qr_token, issued_at`, itemID, token,
		).Scan(&tk.ID, &tk.BookingItemID, &tk.QRToken, &tk.IssuedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, tk)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return tickets, nil
}

// RecordFailedPayment logs a declined charge (no state change to seats).
func (r *Repository) RecordFailedPayment(ctx context.Context, bookingID, idempotencyKey, provider, providerRef, raw string, amount int, currency string) error {
	var keyArg any
	if idempotencyKey != "" {
		keyArg = idempotencyKey
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO payments (booking_id, provider, provider_ref, amount_cents, currency, status, idempotency_key, raw_status)
		 VALUES ($1,$2,$3,$4,$5,'failed',$6,$7)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		bookingID, provider, providerRef, amount, currency, keyArg, raw)
	return err
}

// ListUserBookings returns a user's bookings (BOLA-safe: only their own).
func (r *Repository) ListUserBookings(ctx context.Context, userID string) ([]Booking, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, status, total_cents, currency, created_at, expires_at
		 FROM bookings WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Booking{}
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.Status, &b.TotalCents, &b.Currency, &b.CreatedAt, &b.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetUserBooking returns one booking with items + tickets, owner-checked (BOLA).
func (r *Repository) GetUserBooking(ctx context.Context, bookingID, userID string) (Booking, error) {
	var b Booking
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, status, total_cents, currency, created_at, expires_at
		 FROM bookings WHERE id = $1`, bookingID,
	).Scan(&b.ID, &b.UserID, &b.Status, &b.TotalCents, &b.Currency, &b.CreatedAt, &b.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	if err != nil {
		return Booking{}, err
	}
	if b.UserID != userID {
		return Booking{}, ErrForbidden
	}

	irows, err := r.db.Query(ctx,
		`SELECT bi.id, bi.event_seat_id, s.row_label, s.seat_number, bi.price_cents
		 FROM booking_items bi
		 JOIN event_seats es ON es.id = bi.event_seat_id
		 JOIN seats s ON s.id = es.seat_id
		 WHERE bi.booking_id = $1`, bookingID)
	if err != nil {
		return Booking{}, err
	}
	defer irows.Close()
	for irows.Next() {
		var it Item
		if err := irows.Scan(&it.ID, &it.EventSeatID, &it.RowLabel, &it.SeatNumber, &it.PriceCents); err != nil {
			return Booking{}, err
		}
		b.Items = append(b.Items, it)
	}
	if err := irows.Err(); err != nil {
		return Booking{}, err
	}

	trows, err := r.db.Query(ctx,
		`SELECT t.id, t.booking_item_id, t.qr_token, t.issued_at, t.checked_in_at
		 FROM tickets t JOIN booking_items bi ON bi.id = t.booking_item_id
		 WHERE bi.booking_id = $1`, bookingID)
	if err != nil {
		return Booking{}, err
	}
	defer trows.Close()
	for trows.Next() {
		var tk Ticket
		if err := trows.Scan(&tk.ID, &tk.BookingItemID, &tk.QRToken, &tk.IssuedAt, &tk.CheckedInAt); err != nil {
			return Booking{}, err
		}
		b.Tickets = append(b.Tickets, tk)
	}
	return b, trows.Err()
}

// SweepExpired releases expired holds and expires stale pending bookings,
// returning seats to available. Returns counts for observability.
func (r *Repository) SweepExpired(ctx context.Context) (holds int, bookings int, err error) {
	// Expire holds; free their seats if still held.
	ct, err := r.db.Exec(ctx,
		`WITH expired AS (
		   UPDATE seat_holds SET status = 'expired'
		   WHERE status = 'active' AND expires_at <= now()
		   RETURNING event_seat_id
		 )
		 UPDATE event_seats es SET status = 'available', version = version + 1
		 FROM expired WHERE es.id = expired.event_seat_id AND es.status = 'held'`)
	if err != nil {
		return 0, 0, err
	}
	holds = int(ct.RowsAffected())

	// Expire pending bookings past their window; free their seats.
	ct2, err := r.db.Exec(ctx,
		`WITH expired AS (
		   UPDATE bookings SET status = 'expired'
		   WHERE status = 'pending_payment' AND expires_at IS NOT NULL AND expires_at <= now()
		   RETURNING id
		 )
		 UPDATE event_seats es SET status = 'available', version = version + 1
		 FROM booking_items bi
		 WHERE bi.event_seat_id = es.id AND bi.booking_id IN (SELECT id FROM expired)
		   AND es.status = 'held'`)
	if err != nil {
		return holds, 0, err
	}
	bookings = int(ct2.RowsAffected())
	return holds, bookings, nil
}

func newToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
