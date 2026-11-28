package events

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) CreateEvent(ctx context.Context, in NewEvent) (Event, error) {
	var e Event
	err := r.db.QueryRow(ctx,
		`INSERT INTO events (venue_id, title, category, description, poster_key)
		 VALUES ($1,$2,$3,$4,$5)
		 RETURNING id, venue_id, title, category, description, poster_key, status, created_at`,
		in.VenueID, in.Title, in.Category, in.Description, in.PosterKey,
	).Scan(&e.ID, &e.VenueID, &e.Title, &e.Category, &e.Description, &e.PosterKey, &e.Status, &e.CreatedAt)
	return e, err
}

func (r *Repository) ListPublished(ctx context.Context, category, city string) ([]Event, error) {
	rows, err := r.db.Query(ctx,
		`SELECT e.id, e.venue_id, e.title, e.category, e.description, e.poster_key, e.status, e.created_at,
		        v.name, v.city
		 FROM events e JOIN venues v ON v.id = e.venue_id
		 WHERE e.status = 'published'
		   AND ($1 = '' OR e.category = $1)
		   AND ($2 = '' OR v.city ILIKE '%'||$2||'%')
		 ORDER BY e.created_at DESC LIMIT 200`, category, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.VenueID, &e.Title, &e.Category, &e.Description,
			&e.PosterKey, &e.Status, &e.CreatedAt, &e.VenueName, &e.City); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) GetEvent(ctx context.Context, id string) (Event, error) {
	var e Event
	err := r.db.QueryRow(ctx,
		`SELECT e.id, e.venue_id, e.title, e.category, e.description, e.poster_key, e.status, e.created_at,
		        v.name, v.city
		 FROM events e JOIN venues v ON v.id = e.venue_id WHERE e.id = $1`, id,
	).Scan(&e.ID, &e.VenueID, &e.Title, &e.Category, &e.Description, &e.PosterKey, &e.Status, &e.CreatedAt,
		&e.VenueName, &e.City)
	if errors.Is(err, pgx.ErrNoRows) {
		return Event{}, ErrNotFound
	}
	return e, err
}

func (r *Repository) SetEventStatus(ctx context.Context, id, status string) error {
	ct, err := r.db.Exec(ctx, `UPDATE events SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) CreateSchedule(ctx context.Context, eventID string, in NewSchedule) (Schedule, error) {
	var s Schedule
	err := r.db.QueryRow(ctx,
		`INSERT INTO event_schedules (event_id, starts_at, ends_at)
		 VALUES ($1,$2,$3)
		 RETURNING id, event_id, starts_at, ends_at, status`,
		eventID, in.StartsAt, in.EndsAt,
	).Scan(&s.ID, &s.EventID, &s.StartsAt, &s.EndsAt, &s.Status)
	return s, err
}

func (r *Repository) ListSchedules(ctx context.Context, eventID string) ([]Schedule, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, event_id, starts_at, ends_at, status FROM event_schedules
		 WHERE event_id = $1 ORDER BY starts_at`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Schedule{}
	for rows.Next() {
		var s Schedule
		if err := rows.Scan(&s.ID, &s.EventID, &s.StartsAt, &s.EndsAt, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) GetSchedule(ctx context.Context, id string) (Schedule, string, error) {
	var s Schedule
	var venueID string
	err := r.db.QueryRow(ctx,
		`SELECT es.id, es.event_id, es.starts_at, es.ends_at, es.status, e.venue_id
		 FROM event_schedules es JOIN events e ON e.id = es.event_id WHERE es.id = $1`, id,
	).Scan(&s.ID, &s.EventID, &s.StartsAt, &s.EndsAt, &s.Status, &venueID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Schedule{}, "", ErrNotFound
	}
	return s, venueID, err
}

// GenerateInventory creates one event_seats row per venue seat for the schedule.
// Idempotent via ON CONFLICT DO NOTHING on (event_schedule_id, seat_id).
// Returns the number of rows created.
func (r *Repository) GenerateInventory(ctx context.Context, scheduleID, venueID string, in GenerateInventory) (int, error) {
	currency := in.Currency
	if currency == "" {
		currency = "INR"
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	rows, err := tx.Query(ctx,
		`SELECT s.id, s.section_id FROM seats s
		 JOIN sections sec ON sec.id = s.section_id
		 WHERE sec.venue_id = $1`, venueID)
	if err != nil {
		return 0, err
	}
	type seatRow struct{ seatID, sectionID string }
	var seats []seatRow
	for rows.Next() {
		var sr seatRow
		if err := rows.Scan(&sr.seatID, &sr.sectionID); err != nil {
			rows.Close()
			return 0, err
		}
		seats = append(seats, sr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	created := 0
	for _, sr := range seats {
		price := in.PriceCents
		if p, ok := in.SectionPrices[sr.sectionID]; ok {
			price = p
		}
		ct, err := tx.Exec(ctx,
			`INSERT INTO event_seats (event_schedule_id, seat_id, price_cents, currency)
			 VALUES ($1,$2,$3,$4) ON CONFLICT (event_schedule_id, seat_id) DO NOTHING`,
			scheduleID, sr.seatID, price, currency)
		if err != nil {
			return 0, err
		}
		created += int(ct.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return created, nil
}

// ScheduleInventory loads inventory with seat geometry for a schedule.
func (r *Repository) ScheduleInventory(ctx context.Context, scheduleID string) (ScheduleInventory, error) {
	sched, venueID, err := r.GetSchedule(ctx, scheduleID)
	if err != nil {
		return ScheduleInventory{}, err
	}
	inv := ScheduleInventory{Schedule: sched, VenueID: venueID, Seats: []EventSeat{}}

	rows, err := r.db.Query(ctx,
		`SELECT es.id, es.seat_id, s.section_id, s.row_label, s.seat_number,
		        es.price_cents, es.currency, es.status, g.x, g.y, g.z
		 FROM event_seats es
		 JOIN seats s ON s.id = es.seat_id
		 JOIN seat_geometry g ON g.seat_id = s.id
		 WHERE es.event_schedule_id = $1
		 ORDER BY s.section_id, s.row_label, s.seat_number`, scheduleID)
	if err != nil {
		return ScheduleInventory{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var e EventSeat
		if err := rows.Scan(&e.ID, &e.SeatID, &e.SectionID, &e.RowLabel, &e.SeatNumber,
			&e.PriceCents, &e.Currency, &e.Status, &e.X, &e.Y, &e.Z); err != nil {
			return ScheduleInventory{}, err
		}
		inv.Seats = append(inv.Seats, e)
	}
	return inv, rows.Err()
}
