package recommendations

import (
	"context"
	"testing"

	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/seatintelligence"
)

type stubInv struct{ inv events.ScheduleInventory }

func (s stubInv) ScheduleInventory(context.Context, string) (events.ScheduleInventory, error) {
	return s.inv, nil
}

type stubScorer struct{ scores []seatintelligence.ViewScore }

func (s stubScorer) ScoreVenue(context.Context, string) ([]seatintelligence.ViewScore, seatintelligence.VenueContext, error) {
	return s.scores, seatintelligence.VenueContext{}, nil
}

func fixture() *Service {
	inv := events.ScheduleInventory{
		VenueID: "v1",
		Seats: []events.EventSeat{
			{ID: "es1", SeatID: "s1", RowLabel: "A", SeatNumber: 1, PriceCents: 60000, Currency: "INR", Status: "available"},
			{ID: "es2", SeatID: "s2", RowLabel: "A", SeatNumber: 2, PriceCents: 20000, Currency: "INR", Status: "available"},
			{ID: "es3", SeatID: "s3", RowLabel: "B", SeatNumber: 1, PriceCents: 40000, Currency: "INR", Status: "booked"},
		},
	}
	scores := []seatintelligence.ViewScore{
		{SeatID: "s1", Overall: 95, Explanation: []string{"great"}},
		{SeatID: "s2", Overall: 70, Explanation: []string{"good"}},
		{SeatID: "s3", Overall: 99, Explanation: []string{"best but booked"}},
	}
	return NewService(stubInv{inv}, stubScorer{scores})
}

func TestBestView_RanksByOverall(t *testing.T) {
	recs, err := fixture().Recommend(context.Background(), "sch", BestView, 0, 10)
	if err != nil {
		t.Fatalf("recommend: %v", err)
	}
	// s3 is booked (excluded). s1 (95) beats s2 (70).
	if len(recs) != 2 {
		t.Fatalf("expected 2 available recs, got %d", len(recs))
	}
	if recs[0].SeatID != "s1" || recs[1].SeatID != "s2" {
		t.Errorf("best_view order wrong: %s, %s", recs[0].SeatID, recs[1].SeatID)
	}
}

func TestBestValue_RanksByValue(t *testing.T) {
	recs, _ := fixture().Recommend(context.Background(), "sch", BestValue, 0, 10)
	// value s1 = 95*10000/60000 = 15; s2 = 70*10000/20000 = 35. s2 wins.
	if recs[0].SeatID != "s2" {
		t.Errorf("best_value should rank s2 first (cheaper, good value), got %s", recs[0].SeatID)
	}
}

func TestBudgetFilter(t *testing.T) {
	recs, _ := fixture().Recommend(context.Background(), "sch", BestView, 30000, 10)
	// Only s2 (20000) is under budget; s1 (60000) excluded.
	if len(recs) != 1 || recs[0].SeatID != "s2" {
		t.Errorf("budget filter failed: %+v", recs)
	}
}

func TestDeterministic(t *testing.T) {
	a, _ := fixture().Recommend(context.Background(), "sch", BestView, 0, 10)
	b, _ := fixture().Recommend(context.Background(), "sch", BestView, 0, 10)
	if len(a) != len(b) {
		t.Fatal("length mismatch")
	}
	for i := range a {
		if a[i].SeatID != b[i].SeatID {
			t.Errorf("non-deterministic at %d: %s vs %s", i, a[i].SeatID, b[i].SeatID)
		}
	}
}

func TestExplanationsTraceToInputs(t *testing.T) {
	recs, _ := fixture().Recommend(context.Background(), "sch", BestView, 0, 10)
	// The underlying score explanation ("great") must appear for s1.
	found := false
	for _, r := range recs[0].Reasons {
		if r == "great" {
			found = true
		}
	}
	if !found {
		t.Errorf("recommendation reasons must include the scoring explanation, got %v", recs[0].Reasons)
	}
}

func TestCompare_PreservesOrder(t *testing.T) {
	recs, _ := fixture().Compare(context.Background(), "sch", []string{"s2", "s1"})
	if len(recs) != 2 || recs[0].SeatID != "s2" || recs[1].SeatID != "s1" {
		t.Errorf("compare should preserve requested order, got %+v", recs)
	}
}
