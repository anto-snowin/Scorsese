// Command seed populates a demo cinema so the 3D, booking, and recommendation
// phases have real geometry and inventory to work with.
//
// Coordinate frame: metres, Y-up, origin at the screen base centre. The screen
// is at -Z relative to the audience; seats are placed at increasing +Z, rising
// in +Y (raked). Seat yaw is chosen so forward = (sin yaw, 0, cos yaw) points at
// the screen centre — the same convention the 3D engine uses.
//
// Usage: DATABASE_URL=... go run ./cmd/seed
package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/venues"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Screen centre, in metres.
var screenX, screenZ = 0.0, -1.0

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	vrepo := venues.NewRepository(pool)
	erepo := events.NewRepository(pool)

	const venueName = "Aurora Grand Cinema"
	existing, _ := vrepo.ListVenues(ctx, false)
	for _, v := range existing {
		if v.Name == venueName {
			fmt.Printf("venue %q already seeded (id=%s); skipping\n", venueName, v.ID)
			return nil
		}
	}

	venue, err := vrepo.CreateVenue(ctx, venues.NewVenue{
		Name: venueName, Type: "cinema", City: "Bengaluru", Timezone: "Asia/Kolkata",
	})
	if err != nil {
		return fmt.Errorf("create venue: %w", err)
	}
	fmt.Printf("created venue %s\n", venue.ID)

	// Screen target: 16m wide, 7m tall, centre 3.5m up.
	if _, err := vrepo.CreateTarget(ctx, venue.ID, venues.NewTarget{
		Kind: "screen", X: screenX, Y: 3.5, Z: screenZ, Width: 16, Height: 7,
	}); err != nil {
		return fmt.Errorf("target: %w", err)
	}

	// A support pillar that obstructs some rear-right seats (test fixture).
	if _, err := vrepo.CreateObstacle(ctx, venue.ID, venues.NewObstacle{
		Label: "Support pillar (right)",
		MinX:  3.7, MinY: 0, MinZ: 14.0,
		MaxX: 4.3, MaxY: 5, MaxZ: 14.6,
		Opacity: 1.0,
	}); err != nil {
		return fmt.Errorf("obstacle: %w", err)
	}

	// Three sections across 12 rows (A..L), 16 seats each.
	sections := []struct {
		name      string
		tier      int
		color     string
		rowStart  int
		rowEnd    int
		yBoost    float64
		priceCents int
	}{
		{"Front Stalls", 0, "#C9A24B", 0, 3, 0, 35000},
		{"Rear Stalls", 0, "#8C6A3A", 4, 8, 0, 45000},
		{"Balcony", 1, "#D8BD80", 9, 11, 3.0, 60000},
	}

	rowLabels := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L"}
	const seatsPerRow = 16
	sectionPrices := map[string]int{}

	for _, sec := range sections {
		section, err := vrepo.CreateSection(ctx, venue.ID, venues.NewSection{
			Name: sec.name, Tier: sec.tier, Kind: "seating", DisplayColor: sec.color,
		})
		if err != nil {
			return fmt.Errorf("section %s: %w", sec.name, err)
		}
		sectionPrices[section.ID] = sec.priceCents

		var seats []venues.NewSeat
		for row := sec.rowStart; row <= sec.rowEnd; row++ {
			z := 6.0 + float64(row)*1.1      // depth
			y := float64(row)*0.3 + sec.yBoost // rake + tier elevation
			for s := 0; s < seatsPerRow; s++ {
				x := (float64(s) - 7.5) * 0.95
				yaw := math.Atan2(screenX-x, screenZ-z)
				seats = append(seats, venues.NewSeat{
					RowLabel: rowLabels[row], SeatNumber: s + 1,
					X: round(x), Y: round(y), Z: round(z),
					Yaw: round(yaw), Pitch: 0, EyeHeight: 1.2,
				})
			}
		}
		n, err := vrepo.CreateSeats(ctx, section.ID, seats)
		if err != nil {
			return fmt.Errorf("seats %s: %w", sec.name, err)
		}
		fmt.Printf("  section %s: %d seats\n", sec.name, n)
	}

	if err := vrepo.UpdateVenueStatus(ctx, venue.ID, "published"); err != nil {
		return fmt.Errorf("publish venue: %w", err)
	}
	if err := vrepo.SetGeometryTier(ctx, venue.ID, "approximate"); err != nil {
		return fmt.Errorf("tier: %w", err)
	}

	// Event + schedule + inventory.
	event, err := erepo.CreateEvent(ctx, events.NewEvent{
		VenueID: venue.ID, Title: "Blade Runner 2049 (Re-release)",
		Category: "movie", Description: "A luxury 4K presentation.",
	})
	if err != nil {
		return fmt.Errorf("event: %w", err)
	}
	if err := erepo.SetEventStatus(ctx, event.ID, "published"); err != nil {
		return fmt.Errorf("publish event: %w", err)
	}
	schedule, err := erepo.CreateSchedule(ctx, event.ID, events.NewSchedule{
		StartsAt: time.Now().Add(48 * time.Hour),
	})
	if err != nil {
		return fmt.Errorf("schedule: %w", err)
	}
	created, err := erepo.GenerateInventory(ctx, schedule.ID, venue.ID, events.GenerateInventory{
		PriceCents: 45000, Currency: "INR", SectionPrices: sectionPrices,
	})
	if err != nil {
		return fmt.Errorf("inventory: %w", err)
	}

	fmt.Printf("created event %s, schedule %s, %d inventory seats\n", event.ID, schedule.ID, created)
	fmt.Println("seed complete.")
	return nil
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }
