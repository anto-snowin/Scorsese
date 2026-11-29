package bookings

import (
	"errors"
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/authz"
	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

const maxBody = 1 << 16

func userID(r *http.Request) string {
	if p := authz.PrincipalFrom(r.Context()); p != nil {
		return p.UserID
	}
	return ""
}

func (h *Handler) CreateHold(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SeatIDs []string `json:"seat_ids"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	holds, err := h.svc.Hold(r.Context(), userID(r), in.SeatIDs)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"holds": holds})
}

func (h *Handler) ReleaseHold(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.ReleaseHold(r.Context(), r.PathValue("id"), userID(r)); err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "released"})
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var in struct {
		HoldIDs []string `json:"hold_ids"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	b, err := h.svc.CreateBooking(r.Context(), userID(r), r.Header.Get("Idempotency-Key"), in.HoldIDs)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, b)
}

func (h *Handler) Pay(w http.ResponseWriter, r *http.Request) {
	b, err := h.svc.Pay(r.Context(), userID(r), r.PathValue("id"), r.Header.Get("Idempotency-Key"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, b)
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	bs, err := h.svc.ListBookings(r.Context(), userID(r))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"bookings": bs})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	b, err := h.svc.GetBooking(r.Context(), r.PathValue("id"), userID(r))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, b)
}

func (h *Handler) writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSeatUnavailable):
		httpx.Error(w, http.StatusConflict, "seat_unavailable", "One or more seats are no longer available.")
	case errors.Is(err, ErrHoldInvalid):
		httpx.Error(w, http.StatusConflict, "hold_invalid", "Your seat hold is missing or expired. Please reselect your seats.")
	case errors.Is(err, ErrPaymentFailed):
		httpx.Error(w, http.StatusPaymentRequired, "payment_failed", "The payment was declined.")
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden", "You do not have access to this resource.")
	case errors.Is(err, ErrInvalidState):
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "The request was invalid.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.")
	}
}
