package events

import (
	"errors"
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

const maxBody = 1 << 18 // 256 KiB

// ---------- Public ----------

func (h *Handler) ListPublic(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	evs, err := h.svc.ListPublished(r.Context(), q.Get("category"), q.Get("city"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"events": evs})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	e, sch, err := h.svc.EventWithSchedules(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"event": e, "schedules": sch})
}

func (h *Handler) ScheduleSeatmap(w http.ResponseWriter, r *http.Request) {
	inv, err := h.svc.ScheduleInventory(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, inv)
}

// ---------- Admin ----------

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in NewEvent
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	e, err := h.svc.CreateEvent(r.Context(), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, e)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Publish(r.Context(), r.PathValue("id")); err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "published"})
}

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	var in NewSchedule
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	s, err := h.svc.CreateSchedule(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, s)
}

func (h *Handler) GenerateInventory(w http.ResponseWriter, r *http.Request) {
	var in GenerateInventory
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	n, err := h.svc.GenerateInventory(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]int{"created": n})
}

func (h *Handler) writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Resource not found.")
	case errors.Is(err, ErrValidation):
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "The request was invalid.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.")
	}
}
