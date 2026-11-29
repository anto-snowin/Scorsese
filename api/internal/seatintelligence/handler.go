package seatintelligence

import (
	"errors"
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// SeatView returns the simulated view score for a seat. Public read.
func (h *Handler) SeatView(w http.ResponseWriter, r *http.Request) {
	seatID := r.PathValue("seatId")
	score, err := h.svc.ScoreSeat(r.Context(), seatID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "not_found", "Seat not found.")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not compute the view.")
		return
	}
	httpx.JSON(w, http.StatusOK, score)
}
