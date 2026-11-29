// Package recommendations ranks seats for a schedule by combining deterministic
// view scores (seatintelligence) with live inventory (price, availability).
// Ranking is deterministic and every result carries explanations that trace to
// the actual scoring inputs — no ML, no opaque ranking.
package recommendations

import (
	"context"
	"fmt"
	"sort"

	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/seatintelligence"
)

type Mode string

const (
	BestView  Mode = "best_view"
	BestValue Mode = "best_value"
)

// Recommendation is one ranked seat.
type Recommendation struct {
	SeatID      string                    `json:"seat_id"`
	EventSeatID string                    `json:"event_seat_id"`
	Section     string                    `json:"section_id"`
	RowLabel    string                    `json:"row_label"`
	SeatNumber  int                       `json:"seat_number"`
	PriceCents  int                       `json:"price_cents"`
	Currency    string                    `json:"currency"`
	Status      string                    `json:"status"`
	Overall     int                       `json:"overall"`
	ValueScore  int                       `json:"value_score"`
	Score       seatintelligence.ViewScore `json:"score"`
	Reasons     []string                  `json:"reasons"`
}

// inventoryReader is the slice of events.Service recommendations needs.
type inventoryReader interface {
	ScheduleInventory(ctx context.Context, scheduleID string) (events.ScheduleInventory, error)
}

// scorer is the slice of seatintelligence.Service recommendations needs.
type scorer interface {
	ScoreVenue(ctx context.Context, venueID string) ([]seatintelligence.ViewScore, seatintelligence.VenueContext, error)
}

type Service struct {
	inv   inventoryReader
	score scorer
}

func NewService(inv inventoryReader, score scorer) *Service {
	return &Service{inv: inv, score: score}
}

// build merges inventory + scores into recommendations for a schedule.
// Returns all seats (caller filters/sorts).
func (s *Service) build(ctx context.Context, scheduleID string) ([]Recommendation, error) {
	inventory, err := s.inv.ScheduleInventory(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	scores, _, err := s.score.ScoreVenue(ctx, inventory.VenueID)
	if err != nil {
		return nil, err
	}
	bySeat := make(map[string]seatintelligence.ViewScore, len(scores))
	for _, sc := range scores {
		bySeat[sc.SeatID] = sc
	}

	recs := make([]Recommendation, 0, len(inventory.Seats))
	for _, es := range inventory.Seats {
		sc, ok := bySeat[es.SeatID]
		if !ok {
			continue
		}
		// Value: quality delivered per currency unit (higher is better).
		value := 0
		if es.PriceCents > 0 {
			value = sc.Overall * 10000 / es.PriceCents
		}
		recs = append(recs, Recommendation{
			SeatID:      es.SeatID,
			EventSeatID: es.ID,
			Section:     es.SectionID,
			RowLabel:    es.RowLabel,
			SeatNumber:  es.SeatNumber,
			PriceCents:  es.PriceCents,
			Currency:    es.Currency,
			Status:      es.Status,
			Overall:     sc.Overall,
			ValueScore:  value,
			Score:       sc,
			Reasons:     sc.Explanation,
		})
	}
	return recs, nil
}

// Recommend ranks available seats by mode, optionally capped at a budget.
func (s *Service) Recommend(ctx context.Context, scheduleID string, mode Mode, budgetCents, limit int) ([]Recommendation, error) {
	recs, err := s.build(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	// Only recommend seats a user can actually buy.
	filtered := recs[:0]
	for _, r := range recs {
		if r.Status != "available" {
			continue
		}
		if budgetCents > 0 && r.PriceCents > budgetCents {
			continue
		}
		filtered = append(filtered, r)
	}

	// Deterministic sort: primary metric desc, then seat_id asc as a stable
	// tiebreaker so identical scores always order the same way.
	sort.Slice(filtered, func(i, j int) bool {
		var a, b int
		if mode == BestValue {
			a, b = filtered[i].ValueScore, filtered[j].ValueScore
		} else {
			a, b = filtered[i].Overall, filtered[j].Overall
		}
		if a != b {
			return a > b
		}
		return filtered[i].SeatID < filtered[j].SeatID
	})

	// Prepend a mode-specific headline reason.
	for i := range filtered {
		switch mode {
		case BestValue:
			filtered[i].Reasons = append([]string{
				fmt.Sprintf("Best value: %d/100 view quality for %d %s.",
					filtered[i].Overall, filtered[i].PriceCents/100, filtered[i].Currency),
			}, filtered[i].Reasons...)
		default:
			filtered[i].Reasons = append([]string{
				fmt.Sprintf("Best view: overall score %d/100.", filtered[i].Overall),
			}, filtered[i].Reasons...)
		}
	}

	if limit > 0 && len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

// Compare returns the scores for a specific set of seats (by seat geometry id),
// in the order requested.
func (s *Service) Compare(ctx context.Context, scheduleID string, seatIDs []string) ([]Recommendation, error) {
	recs, err := s.build(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	bySeat := make(map[string]Recommendation, len(recs))
	for _, r := range recs {
		bySeat[r.SeatID] = r
	}
	out := make([]Recommendation, 0, len(seatIDs))
	for _, id := range seatIDs {
		if r, ok := bySeat[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}
