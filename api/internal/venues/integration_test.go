package venues_test

import (
	"context"
	"os"
	"testing"

	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/venues"
	"github.com/jackc/pgx/v5/pgxpool"
)

func pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	p, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(p.Close)
	return p
}

func TestVenueSeatmapRoundTrip(t *testing.T) {
	p := pool(t)
	svc := venues.NewService(venues.NewRepository(p))
	ctx := context.Background()

	v, err := svc.CreateVenue(ctx, venues.NewVenue{Name: "IT Cinema", Type: "cinema", City: "Test"})
	if err != nil {
		t.Fatalf("create venue: %v", err)
	}
	sec, err := svc.CreateSection(ctx, v.ID, venues.NewSection{Name: "Stalls"})
	if err != nil {
		t.Fatalf("create section: %v", err)
	}
	n, err := svc.CreateSeats(ctx, sec.ID, []venues.NewSeat{
		{RowLabel: "A", SeatNumber: 1, X: 0, Y: 0, Z: 5, EyeHeight: 1.2},
		{RowLabel: "A", SeatNumber: 2, X: 1, Y: 0, Z: 5},
	})
	if err != nil || n != 2 {
		t.Fatalf("create seats: n=%d err=%v", n, err)
	}
	if _, err := svc.CreateTarget(ctx, v.ID, venues.NewTarget{Kind: "screen", Y: 3.5, Width: 10, Height: 5}); err != nil {
		t.Fatalf("target: %v", err)
	}

	sm, err := svc.SeatMap(ctx, v.ID)
	if err != nil {
		t.Fatalf("seatmap: %v", err)
	}
	if len(sm.Seats) != 2 || len(sm.Sections) != 1 || len(sm.Targets) != 1 {
		t.Fatalf("seatmap mismatch: seats=%d sections=%d targets=%d", len(sm.Seats), len(sm.Sections), len(sm.Targets))
	}
	// Eye height default applied.
	if sm.Seats[1].EyeHeight != 1.2 {
		t.Errorf("default eye height not applied: %v", sm.Seats[1].EyeHeight)
	}
}

func TestInventoryGeneration(t *testing.T) {
	p := pool(t)
	vsvc := venues.NewService(venues.NewRepository(p))
	esvc := events.NewService(events.NewRepository(p))
	ctx := context.Background()

	v, err := vsvc.CreateVenue(ctx, venues.NewVenue{Name: "IT Arena", Type: "concert", City: "Test"})
	if err != nil {
		t.Fatalf("venue: %v", err)
	}
	sec, _ := vsvc.CreateSection(ctx, v.ID, venues.NewSection{Name: "GA"})
	if _, err := vsvc.CreateSeats(ctx, sec.ID, []venues.NewSeat{
		{RowLabel: "A", SeatNumber: 1, Z: 5}, {RowLabel: "A", SeatNumber: 2, Z: 5},
	}); err != nil {
		t.Fatalf("seats: %v", err)
	}

	ev, err := esvc.CreateEvent(ctx, events.NewEvent{VenueID: v.ID, Title: "Show", Category: "concert"})
	if err != nil {
		t.Fatalf("event: %v", err)
	}
	sch, err := esvc.CreateSchedule(ctx, ev.ID, events.NewSchedule{StartsAt: timeNowPlus()})
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	created, err := esvc.GenerateInventory(ctx, sch.ID, events.GenerateInventory{PriceCents: 1000})
	if err != nil || created != 2 {
		t.Fatalf("inventory: created=%d err=%v", created, err)
	}
	// Idempotent: second run creates nothing.
	again, err := esvc.GenerateInventory(ctx, sch.ID, events.GenerateInventory{PriceCents: 1000})
	if err != nil || again != 0 {
		t.Fatalf("expected idempotent 0, got %d err=%v", again, err)
	}

	inv, err := esvc.ScheduleInventory(ctx, sch.ID)
	if err != nil {
		t.Fatalf("schedule inventory: %v", err)
	}
	if len(inv.Seats) != 2 {
		t.Fatalf("expected 2 inventory seats, got %d", len(inv.Seats))
	}
	for _, s := range inv.Seats {
		if s.Status != "available" || s.PriceCents != 1000 {
			t.Errorf("unexpected inventory seat: %+v", s)
		}
	}
}
