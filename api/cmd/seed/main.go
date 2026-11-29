// Command seed populates demo venues (a cinema and a cricket stadium) so the
// 3D, booking, and recommendation phases have real geometry and inventory.
//
// Coordinate frame: metres, Y-up. Seat yaw is chosen so forward =
// (sin yaw, 0, cos yaw) points at the venue target — the convention the 3D
// engine uses.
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
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	vrepo := venues.NewRepository(pool)
	erepo := events.NewRepository(pool)

	if err := seedCinema(ctx, vrepo, erepo); err != nil {
		return fmt.Errorf("cinema: %w", err)
	}
	if err := seedStadium(ctx, vrepo, erepo); err != nil {
		return fmt.Errorf("stadium: %w", err)
	}
	fmt.Println("seed complete.")
	return nil
}

func exists(ctx context.Context, vrepo *venues.Repository, name string) (string, bool) {
	all, _ := vrepo.ListVenues(ctx, false)
	for _, v := range all {
		if v.Name == name {
			return v.ID, true
		}
	}
	return "", false
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }

// ---------------- Cinema ----------------

func seedCinema(ctx context.Context, vrepo *venues.Repository, erepo *events.Repository) error {
	const name = "Aurora Grand Cinema"
	if id, ok := exists(ctx, vrepo, name); ok {
		fmt.Printf("cinema %q already seeded (id=%s); skipping\n", name, id)
		return nil
	}
	screenX, screenZ := 0.0, -1.0

	venue, err := vrepo.CreateVenue(ctx, venues.NewVenue{
		Name: name, Type: "cinema", City: "Bengaluru", Timezone: "Asia/Kolkata",
	})
	if err != nil {
		return err
	}
	if _, err := vrepo.CreateTarget(ctx, venue.ID, venues.NewTarget{
		Kind: "screen", X: screenX, Y: 3.5, Z: screenZ, Width: 16, Height: 7,
	}); err != nil {
		return err
	}
	if _, err := vrepo.CreateObstacle(ctx, venue.ID, venues.NewObstacle{
		Label: "Support pillar (right)",
		MinX:  3.7, MinY: 0, MinZ: 14.0, MaxX: 4.3, MaxY: 5, MaxZ: 14.6, Opacity: 1.0,
	}); err != nil {
		return err
	}

	sections := []struct {
		name               string
		tier               int
		color              string
		rowStart, rowEnd   int
		yBoost             float64
		priceCents         int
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
			return err
		}
		sectionPrices[section.ID] = sec.priceCents
		var seats []venues.NewSeat
		for row := sec.rowStart; row <= sec.rowEnd; row++ {
			z := 6.0 + float64(row)*1.1
			y := float64(row)*0.3 + sec.yBoost
			for s := 0; s < seatsPerRow; s++ {
				x := (float64(s) - 7.5) * 0.95
				yaw := math.Atan2(screenX-x, screenZ-z)
				seats = append(seats, venues.NewSeat{
					RowLabel: rowLabels[row], SeatNumber: s + 1,
					X: round(x), Y: round(y), Z: round(z), Yaw: round(yaw), EyeHeight: 1.2,
				})
			}
		}
		if _, err := vrepo.CreateSeats(ctx, section.ID, seats); err != nil {
			return err
		}
	}
	_ = vrepo.UpdateVenueStatus(ctx, venue.ID, "published")
	_ = vrepo.SetGeometryTier(ctx, venue.ID, "approximate")

	return publishEvent(ctx, erepo, venue.ID, events.NewEvent{
		VenueID: venue.ID, Title: "Blade Runner 2049 (Re-release)", Category: "movie",
		Description: "A luxury 4K presentation.",
	}, 45000, sectionPrices)
}

// ---------------- Cricket stadium ----------------

func seedStadium(ctx context.Context, vrepo *venues.Repository, erepo *events.Repository) error {
	const name = "Oval Cricket Ground"
	if id, ok := exists(ctx, vrepo, name); ok {
		fmt.Printf("stadium %q already seeded (id=%s); skipping\n", name, id)
		return nil
	}

	venue, err := vrepo.CreateVenue(ctx, venues.NewVenue{
		Name: name, Type: "cricket", City: "Chennai", Timezone: "Asia/Kolkata",
	})
	if err != nil {
		return err
	}
	// Field target at centre; width ~ playing diameter.
	if _, err := vrepo.CreateTarget(ctx, venue.ID, venues.NewTarget{
		Kind: "pitch", X: 0, Y: 0.5, Z: 0, Width: 140, Height: 0,
	}); err != nil {
		return err
	}

	// Compass stands x two tiers = 8 sections. Lower rows 0..7, upper rows 8..13.
	compass := []string{"East", "North", "West", "South"}
	colors := map[string]string{"East": "#C9A24B", "North": "#8C6A3A", "West": "#D8BD80", "South": "#B08A4A"}

	type key struct{ section, row string }
	seatsBySection := map[string][]venues.NewSeat{}
	seatNo := map[key]int{}
	sectionPricesByName := map[string]int{}

	const stepsPerRing = 180
	for row := 0; row < 14; row++ {
		lower := row < 8
		var radius, y float64
		if lower {
			radius = 72 + float64(row)*1.0
			y = 2 + float64(row)*0.6
		} else {
			radius = 84 + float64(row-8)*1.0
			y = 12 + float64(row-8)*0.8
		}
		rowLabel := fmt.Sprintf("R%02d", row)
		for i := 0; i < stepsPerRing; i++ {
			theta := 2 * math.Pi * float64(i) / float64(stepsPerRing)
			x := radius * math.Cos(theta)
			z := radius * math.Sin(theta)
			// Compass quadrant from angle.
			q := int(math.Floor(((theta+math.Pi/4)/(math.Pi/2)))) % 4
			if q < 0 {
				q += 4
			}
			tierName := "Lower"
			if !lower {
				tierName = "Upper"
			}
			secName := compass[q] + " Stand " + tierName
			yaw := math.Atan2(0-x, 0-z) // face the centre
			k := key{secName, rowLabel}
			seatNo[k]++
			seatsBySection[secName] = append(seatsBySection[secName], venues.NewSeat{
				RowLabel: rowLabel, SeatNumber: seatNo[k],
				X: round(x), Y: round(y), Z: round(z), Yaw: round(yaw), EyeHeight: 1.1,
			})
		}
	}

	total := 0
	for secName, seats := range seatsBySection {
		tierN := 0
		price := 90000
		if len(secName) > 5 && secName[len(secName)-5:] == "Upper" {
			tierN = 1
			price = 55000
		}
		base := "East"
		for _, c := range compass {
			if len(secName) >= len(c) && secName[:len(c)] == c {
				base = c
			}
		}
		section, err := vrepo.CreateSection(ctx, venue.ID, venues.NewSection{
			Name: secName, Tier: tierN, Kind: "seating", DisplayColor: colors[base],
		})
		if err != nil {
			return err
		}
		sectionPricesByName[section.ID] = price
		if _, err := vrepo.CreateSeats(ctx, section.ID, seats); err != nil {
			return err
		}
		total += len(seats)
	}
	fmt.Printf("  stadium: %d seats across %d sections\n", total, len(seatsBySection))

	_ = vrepo.UpdateVenueStatus(ctx, venue.ID, "published")
	_ = vrepo.SetGeometryTier(ctx, venue.ID, "approximate")

	return publishEvent(ctx, erepo, venue.ID, events.NewEvent{
		VenueID: venue.ID, Title: "India vs Australia — 1st ODI", Category: "cricket",
		Description: "Day-night ODI under lights.",
	}, 70000, sectionPricesByName)
}

func publishEvent(ctx context.Context, erepo *events.Repository, venueID string, in events.NewEvent, basePrice int, sectionPrices map[string]int) error {
	event, err := erepo.CreateEvent(ctx, in)
	if err != nil {
		return err
	}
	if err := erepo.SetEventStatus(ctx, event.ID, "published"); err != nil {
		return err
	}
	schedule, err := erepo.CreateSchedule(ctx, event.ID, events.NewSchedule{
		StartsAt: time.Now().Add(48 * time.Hour),
	})
	if err != nil {
		return err
	}
	created, err := erepo.GenerateInventory(ctx, schedule.ID, venueID, events.GenerateInventory{
		PriceCents: basePrice, Currency: "INR", SectionPrices: sectionPrices,
	})
	if err != nil {
		return err
	}
	fmt.Printf("  event %q: schedule %s, %d inventory seats\n", in.Title, schedule.ID, created)
	return nil
}
