package bookings_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/audit"
	"github.com/anto-snowin/scorsese/api/internal/bookings"
	"github.com/anto-snowin/scorsese/api/internal/payments"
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

func newSvc(p *pgxpool.Pool) *bookings.Service {
	repo := bookings.NewRepository(p)
	aud := audit.New(p, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return bookings.NewService(repo, payments.NewMockProvider("whsec_test"), aud)
}

// setupSeats creates a venue/section/seats/event/schedule and N available
// event_seats, returning their ids. Also creates a user and returns its id.
func setupSeats(t *testing.T, p *pgxpool.Pool, n int, price int) (userID string, eventSeatIDs []string) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()

	if err := p.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1,'x') RETURNING id`,
		fmt.Sprintf("bk_%d@test.local", suffix)).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}

	// Fixtures stay 'draft' so they never leak into the public catalog.
	var venueID string
	if err := p.QueryRow(ctx,
		`INSERT INTO venues (name, type, status) VALUES ($1,'cinema','draft') RETURNING id`,
		fmt.Sprintf("BKVenue %d", suffix)).Scan(&venueID); err != nil {
		t.Fatalf("venue: %v", err)
	}
	var sectionID string
	if err := p.QueryRow(ctx,
		`INSERT INTO sections (venue_id, name) VALUES ($1,'S') RETURNING id`, venueID).Scan(&sectionID); err != nil {
		t.Fatalf("section: %v", err)
	}
	var eventID, scheduleID string
	if err := p.QueryRow(ctx,
		`INSERT INTO events (venue_id, title, category, status) VALUES ($1,'BKTest','movie','draft') RETURNING id`,
		venueID).Scan(&eventID); err != nil {
		t.Fatalf("event: %v", err)
	}
	if err := p.QueryRow(ctx,
		`INSERT INTO event_schedules (event_id, starts_at) VALUES ($1, now() + interval '2 days') RETURNING id`,
		eventID).Scan(&scheduleID); err != nil {
		t.Fatalf("schedule: %v", err)
	}

	for i := 0; i < n; i++ {
		var seatID, esID string
		if err := p.QueryRow(ctx,
			`INSERT INTO seats (section_id, row_label, seat_number) VALUES ($1,'A',$2) RETURNING id`,
			sectionID, i+1).Scan(&seatID); err != nil {
			t.Fatalf("seat: %v", err)
		}
		if _, err := p.Exec(ctx,
			`INSERT INTO seat_geometry (seat_id, x, y, z) VALUES ($1, $2, 0, 5)`, seatID, float64(i)); err != nil {
			t.Fatalf("geometry: %v", err)
		}
		if err := p.QueryRow(ctx,
			`INSERT INTO event_seats (event_schedule_id, seat_id, price_cents) VALUES ($1,$2,$3) RETURNING id`,
			scheduleID, seatID, price).Scan(&esID); err != nil {
			t.Fatalf("event_seat: %v", err)
		}
		eventSeatIDs = append(eventSeatIDs, esID)
	}
	return userID, eventSeatIDs
}

// The core guarantee: N concurrent holds on the SAME seat -> exactly one wins.
func TestConcurrentHolds_ExactlyOneWins(t *testing.T) {
	p := pool(t)
	svc := newSvc(p)
	userID, seats := setupSeats(t, p, 1, 45000)
	seatID := seats[0]

	const racers = 20
	var success int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := svc.Hold(context.Background(), userID, []string{seatID}); err == nil {
				atomic.AddInt64(&success, 1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if success != 1 {
		t.Fatalf("expected exactly 1 successful hold, got %d", success)
	}

	// The seat must be 'held' exactly once.
	var status string
	_ = p.QueryRow(context.Background(), `SELECT status FROM event_seats WHERE id=$1`, seatID).Scan(&status)
	if status != "held" {
		t.Errorf("seat status = %q, want held", status)
	}
}

// Full lifecycle: hold -> book -> pay -> confirmed + ticket.
func TestBookingLifecycle(t *testing.T) {
	p := pool(t)
	svc := newSvc(p)
	ctx := context.Background()
	userID, seats := setupSeats(t, p, 2, 50000)

	holds, err := svc.Hold(ctx, userID, seats)
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	holdIDs := []string{holds[0].ID, holds[1].ID}

	booking, err := svc.CreateBooking(ctx, userID, "bk-"+userID, holdIDs)
	if err != nil {
		t.Fatalf("book: %v", err)
	}
	if booking.Status != "pending_payment" || booking.TotalCents != 100000 {
		t.Fatalf("unexpected booking: %+v", booking)
	}

	paid, err := svc.Pay(ctx, userID, booking.ID, "pay-"+userID)
	if err != nil {
		t.Fatalf("pay: %v", err)
	}
	if paid.Status != "confirmed" {
		t.Fatalf("booking status = %q, want confirmed", paid.Status)
	}
	if len(paid.Tickets) != 2 {
		t.Fatalf("expected 2 tickets, got %d", len(paid.Tickets))
	}

	// Seats must now be booked.
	for _, es := range seats {
		var status string
		_ = p.QueryRow(ctx, `SELECT status FROM event_seats WHERE id=$1`, es).Scan(&status)
		if status != "booked" {
			t.Errorf("seat %s status = %q, want booked", es, status)
		}
	}
}

// Idempotent payment: paying twice with the same key doesn't double-charge or
// double-issue tickets.
func TestPaymentIdempotency(t *testing.T) {
	p := pool(t)
	svc := newSvc(p)
	ctx := context.Background()
	userID, seats := setupSeats(t, p, 1, 30000)

	holds, _ := svc.Hold(ctx, userID, seats)
	booking, _ := svc.CreateBooking(ctx, userID, "bk2-"+userID, []string{holds[0].ID})

	payKey := "pay2-" + userID
	first, err := svc.Pay(ctx, userID, booking.ID, payKey)
	if err != nil {
		t.Fatalf("pay 1: %v", err)
	}
	second, err := svc.Pay(ctx, userID, booking.ID, payKey)
	if err != nil {
		t.Fatalf("pay 2 (replay): %v", err)
	}
	if first.Status != "confirmed" || second.Status != "confirmed" {
		t.Fatal("both should be confirmed")
	}

	var paymentCount, ticketCount int
	_ = p.QueryRow(ctx, `SELECT count(*) FROM payments WHERE booking_id=$1 AND status='succeeded'`, booking.ID).Scan(&paymentCount)
	_ = p.QueryRow(ctx, `SELECT count(*) FROM tickets t JOIN booking_items bi ON bi.id=t.booking_item_id WHERE bi.booking_id=$1`, booking.ID).Scan(&ticketCount)
	if paymentCount != 1 {
		t.Errorf("expected 1 successful payment, got %d", paymentCount)
	}
	if ticketCount != 1 {
		t.Errorf("expected 1 ticket, got %d", ticketCount)
	}
}

// A declined charge (fail sentinel) leaves the booking unconfirmed.
func TestPaymentDeclined(t *testing.T) {
	p := pool(t)
	svc := newSvc(p)
	ctx := context.Background()
	userID, seats := setupSeats(t, p, 1, payments.FailSentinelCents)

	holds, _ := svc.Hold(ctx, userID, seats)
	booking, _ := svc.CreateBooking(ctx, userID, "bk3-"+userID, []string{holds[0].ID})

	if _, err := svc.Pay(ctx, userID, booking.ID, "pay3-"+userID); err == nil {
		t.Fatal("expected payment to fail for sentinel amount")
	}
	var status string
	_ = p.QueryRow(ctx, `SELECT status FROM bookings WHERE id=$1`, booking.ID).Scan(&status)
	if status == "confirmed" {
		t.Error("declined booking must not be confirmed")
	}
}

// Releasing a hold returns the seat to available.
func TestReleaseHold(t *testing.T) {
	p := pool(t)
	svc := newSvc(p)
	ctx := context.Background()
	userID, seats := setupSeats(t, p, 1, 10000)

	holds, _ := svc.Hold(ctx, userID, seats)
	if err := svc.ReleaseHold(ctx, holds[0].ID, userID); err != nil {
		t.Fatalf("release: %v", err)
	}
	var status string
	_ = p.QueryRow(ctx, `SELECT status FROM event_seats WHERE id=$1`, seats[0]).Scan(&status)
	if status != "available" {
		t.Errorf("seat status = %q, want available after release", status)
	}
	// The seat can be held again now that it's free.
	if _, err := svc.Hold(ctx, userID, seats); err != nil {
		t.Errorf("re-hold after release failed: %v", err)
	}
}
