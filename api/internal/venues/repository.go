package venues

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("venue not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) CreateVenue(ctx context.Context, in NewVenue) (Venue, error) {
	var v Venue
	err := r.db.QueryRow(ctx,
		`INSERT INTO venues (name, type, city, timezone)
		 VALUES ($1, $2, $3, COALESCE(NULLIF($4,''),'UTC'))
		 RETURNING id, name, type, city, timezone, geometry_tier, status, created_at`,
		in.Name, in.Type, in.City, in.Timezone,
	).Scan(&v.ID, &v.Name, &v.Type, &v.City, &v.Timezone, &v.GeometryTier, &v.Status, &v.CreatedAt)
	return v, err
}

func (r *Repository) ListVenues(ctx context.Context, onlyPublished bool) ([]Venue, error) {
	q := `SELECT id, name, type, city, timezone, geometry_tier, status, created_at FROM venues`
	if onlyPublished {
		q += ` WHERE status = 'published'`
	}
	q += ` ORDER BY created_at DESC LIMIT 200`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Venue{}
	for rows.Next() {
		var v Venue
		if err := rows.Scan(&v.ID, &v.Name, &v.Type, &v.City, &v.Timezone, &v.GeometryTier, &v.Status, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *Repository) GetVenue(ctx context.Context, id string) (Venue, error) {
	var v Venue
	err := r.db.QueryRow(ctx,
		`SELECT id, name, type, city, timezone, geometry_tier, status, created_at
		 FROM venues WHERE id = $1`, id,
	).Scan(&v.ID, &v.Name, &v.Type, &v.City, &v.Timezone, &v.GeometryTier, &v.Status, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Venue{}, ErrNotFound
	}
	return v, err
}

func (r *Repository) UpdateVenueStatus(ctx context.Context, id, status string) error {
	ct, err := r.db.Exec(ctx, `UPDATE venues SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) SetGeometryTier(ctx context.Context, id, tier string) error {
	ct, err := r.db.Exec(ctx, `UPDATE venues SET geometry_tier = $2 WHERE id = $1`, id, tier)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) CreateSection(ctx context.Context, venueID string, in NewSection) (Section, error) {
	color := in.DisplayColor
	if color == "" {
		color = "#C9A24B"
	}
	kind := in.Kind
	if kind == "" {
		kind = "seating"
	}
	var s Section
	err := r.db.QueryRow(ctx,
		`INSERT INTO sections (venue_id, name, tier, kind, display_color)
		 VALUES ($1,$2,$3,$4,$5)
		 RETURNING id, venue_id, name, tier, kind, display_color`,
		venueID, in.Name, in.Tier, kind, color,
	).Scan(&s.ID, &s.VenueID, &s.Name, &s.Tier, &s.Kind, &s.DisplayColor)
	return s, err
}

// CreateSeats bulk-inserts seats with geometry in a single transaction.
func (r *Repository) CreateSeats(ctx context.Context, sectionID string, seats []NewSeat) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	count := 0
	for _, s := range seats {
		eye := s.EyeHeight
		if eye == 0 {
			eye = 1.2
		}
		var seatID string
		if err := tx.QueryRow(ctx,
			`INSERT INTO seats (section_id, row_label, seat_number)
			 VALUES ($1,$2,$3) RETURNING id`,
			sectionID, s.RowLabel, s.SeatNumber,
		).Scan(&seatID); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO seat_geometry (seat_id, x, y, z, yaw, pitch, eye_height)
			 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			seatID, s.X, s.Y, s.Z, s.Yaw, s.Pitch, eye,
		); err != nil {
			return 0, err
		}
		count++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repository) CreateTarget(ctx context.Context, venueID string, in NewTarget) (Target, error) {
	var t Target
	err := r.db.QueryRow(ctx,
		`INSERT INTO venue_targets (venue_id, kind, x, y, z, width, height)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)
		 RETURNING id, kind, x, y, z, width, height`,
		venueID, in.Kind, in.X, in.Y, in.Z, in.Width, in.Height,
	).Scan(&t.ID, &t.Kind, &t.X, &t.Y, &t.Z, &t.Width, &t.Height)
	return t, err
}

func (r *Repository) CreateObstacle(ctx context.Context, venueID string, in NewObstacle) (Obstacle, error) {
	op := in.Opacity
	if op == 0 {
		op = 1.0
	}
	var o Obstacle
	err := r.db.QueryRow(ctx,
		`INSERT INTO venue_obstacles (venue_id, label, min_x, min_y, min_z, max_x, max_y, max_z, opacity)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		 RETURNING id, label, min_x, min_y, min_z, max_x, max_y, max_z, opacity`,
		venueID, in.Label, in.MinX, in.MinY, in.MinZ, in.MaxX, in.MaxY, in.MaxZ, op,
	).Scan(&o.ID, &o.Label, &o.MinX, &o.MinY, &o.MinZ, &o.MaxX, &o.MaxY, &o.MaxZ, &o.Opacity)
	return o, err
}

// SeatMap loads the full geometry for a venue.
func (r *Repository) SeatMap(ctx context.Context, venueID string) (SeatMap, error) {
	venue, err := r.GetVenue(ctx, venueID)
	if err != nil {
		return SeatMap{}, err
	}
	sm := SeatMap{Venue: venue, Sections: []Section{}, Seats: []Seat{}, Targets: []Target{}, Obstacles: []Obstacle{}}

	secRows, err := r.db.Query(ctx,
		`SELECT id, venue_id, name, tier, kind, display_color FROM sections WHERE venue_id = $1 ORDER BY tier, name`, venueID)
	if err != nil {
		return SeatMap{}, err
	}
	defer secRows.Close()
	for secRows.Next() {
		var s Section
		if err := secRows.Scan(&s.ID, &s.VenueID, &s.Name, &s.Tier, &s.Kind, &s.DisplayColor); err != nil {
			return SeatMap{}, err
		}
		sm.Sections = append(sm.Sections, s)
	}
	if err := secRows.Err(); err != nil {
		return SeatMap{}, err
	}

	seatRows, err := r.db.Query(ctx,
		`SELECT s.id, s.section_id, s.row_label, s.seat_number,
		        g.x, g.y, g.z, g.yaw, g.pitch, g.eye_height, g.geometry_tier
		 FROM seats s
		 JOIN sections sec ON sec.id = s.section_id
		 JOIN seat_geometry g ON g.seat_id = s.id
		 WHERE sec.venue_id = $1
		 ORDER BY s.section_id, s.row_label, s.seat_number`, venueID)
	if err != nil {
		return SeatMap{}, err
	}
	defer seatRows.Close()
	for seatRows.Next() {
		var s Seat
		if err := seatRows.Scan(&s.ID, &s.SectionID, &s.RowLabel, &s.SeatNumber,
			&s.X, &s.Y, &s.Z, &s.Yaw, &s.Pitch, &s.EyeHeight, &s.Tier); err != nil {
			return SeatMap{}, err
		}
		sm.Seats = append(sm.Seats, s)
	}
	if err := seatRows.Err(); err != nil {
		return SeatMap{}, err
	}

	tRows, err := r.db.Query(ctx,
		`SELECT id, kind, x, y, z, width, height FROM venue_targets WHERE venue_id = $1`, venueID)
	if err != nil {
		return SeatMap{}, err
	}
	defer tRows.Close()
	for tRows.Next() {
		var t Target
		if err := tRows.Scan(&t.ID, &t.Kind, &t.X, &t.Y, &t.Z, &t.Width, &t.Height); err != nil {
			return SeatMap{}, err
		}
		sm.Targets = append(sm.Targets, t)
	}
	if err := tRows.Err(); err != nil {
		return SeatMap{}, err
	}

	oRows, err := r.db.Query(ctx,
		`SELECT id, label, min_x, min_y, min_z, max_x, max_y, max_z, opacity FROM venue_obstacles WHERE venue_id = $1`, venueID)
	if err != nil {
		return SeatMap{}, err
	}
	defer oRows.Close()
	for oRows.Next() {
		var o Obstacle
		if err := oRows.Scan(&o.ID, &o.Label, &o.MinX, &o.MinY, &o.MinZ, &o.MaxX, &o.MaxY, &o.MaxZ, &o.Opacity); err != nil {
			return SeatMap{}, err
		}
		sm.Obstacles = append(sm.Obstacles, o)
	}
	return sm, oRows.Err()
}
