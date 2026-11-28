package venues

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrValidation = errors.New("validation failed")
)

var (
	validVenueTypes  = set("cinema", "cricket", "football", "sports", "concert")
	validTiers       = set("approximate", "calibrated", "verified")
	validTargetKinds = set("screen", "stage", "pitch", "goal")
	validStatuses    = set("draft", "published", "archived")
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateVenue(ctx context.Context, in NewVenue) (Venue, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || !validVenueTypes[in.Type] {
		return Venue{}, ErrValidation
	}
	return s.repo.CreateVenue(ctx, in)
}

func (s *Service) ListVenues(ctx context.Context, onlyPublished bool) ([]Venue, error) {
	return s.repo.ListVenues(ctx, onlyPublished)
}

func (s *Service) GetVenue(ctx context.Context, id string) (Venue, error) {
	return s.repo.GetVenue(ctx, id)
}

func (s *Service) SetStatus(ctx context.Context, id, status string) error {
	if !validStatuses[status] {
		return ErrValidation
	}
	return s.repo.UpdateVenueStatus(ctx, id, status)
}

func (s *Service) SetGeometryTier(ctx context.Context, id, tier string) error {
	if !validTiers[tier] {
		return ErrValidation
	}
	return s.repo.SetGeometryTier(ctx, id, tier)
}

func (s *Service) CreateSection(ctx context.Context, venueID string, in NewSection) (Section, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return Section{}, ErrValidation
	}
	if in.Kind != "" && in.Kind != "seating" && in.Kind != "standing" && in.Kind != "field" {
		return Section{}, ErrValidation
	}
	return s.repo.CreateSection(ctx, venueID, in)
}

func (s *Service) CreateSeats(ctx context.Context, sectionID string, seats []NewSeat) (int, error) {
	if len(seats) == 0 || len(seats) > 5000 {
		return 0, ErrValidation
	}
	for _, seat := range seats {
		if strings.TrimSpace(seat.RowLabel) == "" || seat.SeatNumber <= 0 {
			return 0, ErrValidation
		}
	}
	return s.repo.CreateSeats(ctx, sectionID, seats)
}

func (s *Service) CreateTarget(ctx context.Context, venueID string, in NewTarget) (Target, error) {
	if !validTargetKinds[in.Kind] {
		return Target{}, ErrValidation
	}
	return s.repo.CreateTarget(ctx, venueID, in)
}

func (s *Service) CreateObstacle(ctx context.Context, venueID string, in NewObstacle) (Obstacle, error) {
	if in.MaxX < in.MinX || in.MaxY < in.MinY || in.MaxZ < in.MinZ {
		return Obstacle{}, ErrValidation
	}
	return s.repo.CreateObstacle(ctx, venueID, in)
}

func (s *Service) SeatMap(ctx context.Context, venueID string) (SeatMap, error) {
	return s.repo.SeatMap(ctx, venueID)
}

func set(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, i := range items {
		m[i] = true
	}
	return m
}
