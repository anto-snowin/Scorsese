package seatintelligence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("seat not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// VenueContext is everything needed to score seats in a venue.
type VenueContext struct {
	VenueID      string
	VenueType    string
	GeometryTier string
	Target       Vec3
	HasTarget    bool
	Obstacles    []AABB
}

func (r *Repository) loadVenueContext(ctx context.Context, venueID, venueType, tier string) (VenueContext, error) {
	vc := VenueContext{VenueID: venueID, VenueType: venueType, GeometryTier: tier}

	// Primary target: prefer screen, then stage, then pitch, then goal.
	var t Vec3
	err := r.db.QueryRow(ctx,
		`SELECT x, y, z FROM venue_targets WHERE venue_id = $1
		 ORDER BY CASE kind WHEN 'screen' THEN 0 WHEN 'stage' THEN 1
		          WHEN 'pitch' THEN 2 ELSE 3 END LIMIT 1`, venueID,
	).Scan(&t.X, &t.Y, &t.Z)
	if err == nil {
		vc.Target = t
		vc.HasTarget = true
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return VenueContext{}, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT label, min_x, min_y, min_z, max_x, max_y, max_z
		 FROM venue_obstacles WHERE venue_id = $1`, venueID)
	if err != nil {
		return VenueContext{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var o AABB
		if err := rows.Scan(&o.Label, &o.Min.X, &o.Min.Y, &o.Min.Z, &o.Max.X, &o.Max.Y, &o.Max.Z); err != nil {
			return VenueContext{}, err
		}
		vc.Obstacles = append(vc.Obstacles, o)
	}
	return vc, rows.Err()
}

// SeatContext loads one seat's geometry plus its venue scoring context.
func (r *Repository) SeatContext(ctx context.Context, seatID string) (Seat, VenueContext, error) {
	var s Seat
	var venueID, venueType, tier string
	err := r.db.QueryRow(ctx,
		`SELECT s.id, g.x, g.y, g.z, g.yaw, g.eye_height, g.geometry_tier, v.id, v.type
		 FROM seats s
		 JOIN sections sec ON sec.id = s.section_id
		 JOIN venues v ON v.id = sec.venue_id
		 JOIN seat_geometry g ON g.seat_id = s.id
		 WHERE s.id = $1`, seatID,
	).Scan(&s.ID, &s.X, &s.Y, &s.Z, &s.Yaw, &s.EyeHeight, &tier, &venueID, &venueType)
	if errors.Is(err, pgx.ErrNoRows) {
		return Seat{}, VenueContext{}, ErrNotFound
	}
	if err != nil {
		return Seat{}, VenueContext{}, err
	}
	vc, err := r.loadVenueContext(ctx, venueID, venueType, tier)
	return s, vc, err
}

// VenueSeats loads all seats of a venue plus the shared context (for batch
// scoring / recommendations).
func (r *Repository) VenueSeats(ctx context.Context, venueID string) ([]Seat, VenueContext, error) {
	var venueType, tier string
	if err := r.db.QueryRow(ctx,
		`SELECT type, geometry_tier FROM venues WHERE id = $1`, venueID,
	).Scan(&venueType, &tier); errors.Is(err, pgx.ErrNoRows) {
		return nil, VenueContext{}, ErrNotFound
	} else if err != nil {
		return nil, VenueContext{}, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT s.id, g.x, g.y, g.z, g.yaw, g.eye_height
		 FROM seats s
		 JOIN sections sec ON sec.id = s.section_id
		 JOIN seat_geometry g ON g.seat_id = s.id
		 WHERE sec.venue_id = $1`, venueID)
	if err != nil {
		return nil, VenueContext{}, err
	}
	defer rows.Close()
	var seats []Seat
	for rows.Next() {
		var s Seat
		if err := rows.Scan(&s.ID, &s.X, &s.Y, &s.Z, &s.Yaw, &s.EyeHeight); err != nil {
			return nil, VenueContext{}, err
		}
		seats = append(seats, s)
	}
	if err := rows.Err(); err != nil {
		return nil, VenueContext{}, err
	}
	vc, err := r.loadVenueContext(ctx, venueID, venueType, tier)
	return seats, vc, err
}
