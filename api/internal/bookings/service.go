package bookings

import (
	"context"
	"errors"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/audit"
	"github.com/anto-snowin/scorsese/api/internal/payments"
)

var ErrPaymentFailed = errors.New("payment failed")

type Service struct {
	repo       *Repository
	provider   payments.Provider
	audit      *audit.Logger
	holdTTL    time.Duration
	bookingTTL time.Duration
}

func NewService(repo *Repository, provider payments.Provider, aud *audit.Logger) *Service {
	return &Service{
		repo:       repo,
		provider:   provider,
		audit:      aud,
		holdTTL:    10 * time.Minute,
		bookingTTL: 15 * time.Minute,
	}
}

func (s *Service) Hold(ctx context.Context, userID string, seatIDs []string) ([]Hold, error) {
	if len(seatIDs) == 0 || len(seatIDs) > 10 {
		return nil, ErrInvalidState
	}
	return s.repo.CreateHolds(ctx, userID, seatIDs, s.holdTTL)
}

func (s *Service) ReleaseHold(ctx context.Context, holdID, userID string) error {
	return s.repo.ReleaseHold(ctx, holdID, userID)
}

func (s *Service) CreateBooking(ctx context.Context, userID, idempotencyKey string, holdIDs []string) (Booking, error) {
	if existing, found, err := s.repo.FindBookingByIdempotencyKey(ctx, userID, idempotencyKey); err != nil {
		return Booking{}, err
	} else if found {
		return existing, nil // idempotent replay
	}
	if len(holdIDs) == 0 {
		return Booking{}, ErrHoldInvalid
	}
	b, err := s.repo.CreateBooking(ctx, userID, idempotencyKey, holdIDs, s.bookingTTL)
	if err == nil {
		s.audit.Record(ctx, &userID, "booking.create", "booking", b.ID, "", map[string]any{"total_cents": b.TotalCents})
	}
	return b, err
}

// Pay charges the booking via the payment provider and, on success, confirms
// the booking and issues tickets. Idempotent on the payment idempotency key.
func (s *Service) Pay(ctx context.Context, userID, bookingID, idempotencyKey string) (Booking, error) {
	booking, seatIDs, err := s.repo.BookingPayable(ctx, bookingID, userID)
	if err != nil {
		return Booking{}, err
	}
	if booking.Status == "confirmed" {
		return s.repo.GetUserBooking(ctx, bookingID, userID) // already paid
	}
	if booking.Status != "pending_payment" {
		return Booking{}, ErrInvalidState
	}

	// Idempotent replay: a prior successful charge with this key.
	if bid, found, err := s.repo.FindSucceededPayment(ctx, idempotencyKey); err != nil {
		return Booking{}, err
	} else if found && bid == bookingID {
		return s.repo.GetUserBooking(ctx, bookingID, userID)
	}

	res, err := s.provider.Charge(payments.ChargeRequest{
		BookingID:      bookingID,
		AmountCents:    booking.TotalCents,
		Currency:       booking.Currency,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		return Booking{}, err
	}

	if res.Status != "succeeded" {
		_ = s.repo.RecordFailedPayment(ctx, bookingID, idempotencyKey, s.provider.Name(), res.ProviderRef, res.Raw, booking.TotalCents, booking.Currency)
		s.audit.Record(ctx, &userID, "payment.failed", "booking", bookingID, "", nil)
		return Booking{}, ErrPaymentFailed
	}

	if _, err := s.repo.ConfirmPayment(ctx, bookingID, idempotencyKey, s.provider.Name(), res.ProviderRef, res.Raw, booking.TotalCents, booking.Currency, seatIDs); err != nil {
		return Booking{}, err
	}
	s.audit.Record(ctx, &userID, "payment.succeeded", "booking", bookingID, "", map[string]any{"amount_cents": booking.TotalCents})
	return s.repo.GetUserBooking(ctx, bookingID, userID)
}

func (s *Service) ListBookings(ctx context.Context, userID string) ([]Booking, error) {
	return s.repo.ListUserBookings(ctx, userID)
}

func (s *Service) GetBooking(ctx context.Context, bookingID, userID string) (Booking, error) {
	return s.repo.GetUserBooking(ctx, bookingID, userID)
}

func (s *Service) Sweep(ctx context.Context) (int, int, error) {
	return s.repo.SweepExpired(ctx)
}
