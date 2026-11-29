package seatintelligence

import "context"

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// ScoreSeat computes the view score for a single seat.
func (s *Service) ScoreSeat(ctx context.Context, seatID string) (ViewScore, error) {
	seat, vc, err := s.repo.SeatContext(ctx, seatID)
	if err != nil {
		return ViewScore{}, err
	}
	if !vc.HasTarget {
		// No target configured; return a neutral, clearly-labelled result.
		vs := ViewScore{
			SeatID:       seat.ID,
			GeometryTier: vc.GeometryTier,
			AlgoVersion:  AlgoVersion,
			Explanation:  []string{"No viewing target configured for this venue."},
		}
		return vs, nil
	}
	return ScoreSeat(seat, vc.Target, vc.Obstacles, vc.VenueType, vc.GeometryTier), nil
}

// ScoreVenue scores every seat in a venue (used by recommendations).
func (s *Service) ScoreVenue(ctx context.Context, venueID string) ([]ViewScore, VenueContext, error) {
	seats, vc, err := s.repo.VenueSeats(ctx, venueID)
	if err != nil {
		return nil, VenueContext{}, err
	}
	out := make([]ViewScore, 0, len(seats))
	for _, seat := range seats {
		if vc.HasTarget {
			out = append(out, ScoreSeat(seat, vc.Target, vc.Obstacles, vc.VenueType, vc.GeometryTier))
		}
	}
	return out, vc, nil
}
