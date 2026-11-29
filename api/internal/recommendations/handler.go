package recommendations

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Recommend: GET /schedules/{id}/recommendations?mode=&budget=&limit=
func (h *Handler) Recommend(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mode := Mode(q.Get("mode"))
	if mode != BestValue {
		mode = BestView
	}
	budget, _ := strconv.Atoi(q.Get("budget"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	recs, err := h.svc.Recommend(r.Context(), r.PathValue("id"), mode, budget, limit)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"mode": mode, "recommendations": recs})
}

// Compare: POST /schedules/{id}/compare {seat_ids: []}
func (h *Handler) Compare(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SeatIDs []string `json:"seat_ids"`
	}
	if !httpx.DecodeJSON(w, r, &in, 1<<16) {
		return
	}
	if len(in.SeatIDs) == 0 || len(in.SeatIDs) > 8 {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "Provide 1–8 seats to compare.")
		return
	}
	recs, err := h.svc.Compare(r.Context(), r.PathValue("id"), in.SeatIDs)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"seats": recs})
}

func (h *Handler) writeErr(w http.ResponseWriter, err error) {
	if errors.Is(err, events.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "Schedule not found.")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not compute recommendations.")
}
