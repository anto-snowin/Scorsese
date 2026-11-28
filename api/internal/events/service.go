package events

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrValidation = errors.New("validation failed")

var validCategories = map[string]bool{
	"movie": true, "cricket": true, "football": true, "concert": true, "sports": true,
}

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateEvent(ctx context.Context, in NewEvent) (Event, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || in.VenueID == "" || !validCategories[in.Category] {
		return Event{}, ErrValidation
	}
	return s.repo.CreateEvent(ctx, in)
}

func (s *Service) ListPublished(ctx context.Context, category, city string) ([]Event, error) {
	if category != "" && !validCategories[category] {
		return nil, ErrValidation
	}
	return s.repo.ListPublished(ctx, category, city)
}

func (s *Service) EventWithSchedules(ctx context.Context, id string) (Event, []Schedule, error) {
	e, err := s.repo.GetEvent(ctx, id)
	if err != nil {
		return Event{}, nil, err
	}
	sch, err := s.repo.ListSchedules(ctx, id)
	if err != nil {
		return Event{}, nil, err
	}
	return e, sch, nil
}

func (s *Service) Publish(ctx context.Context, id string) error {
	return s.repo.SetEventStatus(ctx, id, "published")
}

func (s *Service) CreateSchedule(ctx context.Context, eventID string, in NewSchedule) (Schedule, error) {
	if in.StartsAt.IsZero() || in.StartsAt.Before(time.Now().Add(-24*time.Hour)) {
		return Schedule{}, ErrValidation
	}
	return s.repo.CreateSchedule(ctx, eventID, in)
}

func (s *Service) GenerateInventory(ctx context.Context, scheduleID string, in GenerateInventory) (int, error) {
	if in.PriceCents < 0 {
		return 0, ErrValidation
	}
	_, venueID, err := s.repo.GetSchedule(ctx, scheduleID)
	if err != nil {
		return 0, err
	}
	return s.repo.GenerateInventory(ctx, scheduleID, venueID, in)
}

func (s *Service) ScheduleInventory(ctx context.Context, scheduleID string) (ScheduleInventory, error) {
	return s.repo.ScheduleInventory(ctx, scheduleID)
}
