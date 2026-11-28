package venues

import (
	"errors"
	"net/http"

	"github.com/anto-snowin/scorsese/api/internal/platform/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

const maxBody = 1 << 20 // 1 MiB (seat batches can be large)

// ---------- Public reads ----------

func (h *Handler) ListPublic(w http.ResponseWriter, r *http.Request) {
	vs, err := h.svc.ListVenues(r.Context(), true)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load venues.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"venues": vs})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	v, err := h.svc.GetVenue(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, v)
}

func (h *Handler) SeatMap(w http.ResponseWriter, r *http.Request) {
	sm, err := h.svc.SeatMap(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, sm)
}

// ---------- Admin writes ----------

func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	vs, err := h.svc.ListVenues(r.Context(), false)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load venues.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"venues": vs})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in NewVenue
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	v, err := h.svc.CreateVenue(r.Context(), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, v)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.SetStatus(r.Context(), r.PathValue("id"), "published"); err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "published"})
}

func (h *Handler) Calibrate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tier string `json:"geometry_tier"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	if err := h.svc.SetGeometryTier(r.Context(), r.PathValue("id"), in.Tier); err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"geometry_tier": in.Tier})
}

func (h *Handler) CreateSection(w http.ResponseWriter, r *http.Request) {
	var in NewSection
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	s, err := h.svc.CreateSection(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, s)
}

func (h *Handler) CreateSeats(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Seats []NewSeat `json:"seats"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	n, err := h.svc.CreateSeats(r.Context(), r.PathValue("id"), in.Seats)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]int{"created": n})
}

func (h *Handler) CreateTarget(w http.ResponseWriter, r *http.Request) {
	var in NewTarget
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	t, err := h.svc.CreateTarget(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (h *Handler) CreateObstacle(w http.ResponseWriter, r *http.Request) {
	var in NewObstacle
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	o, err := h.svc.CreateObstacle(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, o)
}

func (h *Handler) writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Venue not found.")
	case errors.Is(err, ErrValidation):
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "The request was invalid.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.")
	}
}
