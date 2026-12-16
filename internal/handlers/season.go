package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type SeasonService interface {
	CreateFromRequest(ctx context.Context, req models.CreateSeasonRequest) (*models.Season, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Season, error)
	ListSources(ctx context.Context, id uuid.UUID) ([]models.SeasonSource, error)
	SetMonitoring(ctx context.Context, id uuid.UUID, enabled bool) error
	RequestDiscovery(ctx context.Context, id uuid.UUID) error
}

type SeasonHandler struct {
	service SeasonService
}

func NewSeasonHandler(service SeasonService) *SeasonHandler {
	return &SeasonHandler{service: service}
}

func (h *SeasonHandler) RegisterRoutes(mux *http.ServeMux, admin func(http.Handler) http.Handler) {
	mux.HandleFunc("GET /api/seasons/{id}", h.GetByID)

	mux.Handle("POST /api/seasons", admin(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/seasons/{id}/sources", admin(http.HandlerFunc(h.ListSources)))
	mux.Handle("PATCH /api/seasons/{id}/monitoring", admin(http.HandlerFunc(h.SetMonitoring)))
	mux.Handle("POST /api/seasons/{id}/discover", admin(http.HandlerFunc(h.RequestDiscovery)))
}

func (h *SeasonHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSeasonRequest
	if err := readJSON(w, r, &req); err != nil {
		writeRequestError(w, err)
		return
	}

	season, err := h.service.CreateFromRequest(r.Context(), req)
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	w.Header().Set("Location", "/api/seasons/"+season.ID.String())

	writeJSON(w, http.StatusCreated, season)
}

func (h *SeasonHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := readPathID(r, "id")
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	season, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, season)
}

func (h *SeasonHandler) ListSources(w http.ResponseWriter, r *http.Request) {
	id, err := readPathID(r, "id")
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	sources, err := h.service.ListSources(r.Context(), id)
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, sources)
}

func (h *SeasonHandler) SetMonitoring(w http.ResponseWriter, r *http.Request) {
	id, err := readPathID(r, "id")
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	var req models.SetMonitoringRequest

	if err := readJSON(w, r, &req); err != nil {
		writeRequestError(w, err)
		return
	}

	if req.Enabled == nil {
		writeSeasonError(w, fmt.Errorf("%w: enabled", models.ErrRequiredField))
		return
	}

	err = h.service.SetMonitoring(r.Context(), id, *req.Enabled)
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SeasonHandler) RequestDiscovery(w http.ResponseWriter, r *http.Request) {
	id, err := readPathID(r, "id")
	if err != nil {
		writeSeasonError(w, err)
		return
	}

	if err := h.service.RequestDiscovery(r.Context(), id); err != nil {
		writeSeasonError(w, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func writeSeasonError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidID):
		writeError(w, http.StatusBadRequest, models.ErrInvalidID.Error())

	case errors.Is(err, models.ErrRequiredField):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, models.ErrSeasonNotFound):
		writeError(w, http.StatusNotFound, models.ErrSeasonNotFound.Error())

	case errors.Is(err, models.ErrCompetitionNotFound):
		writeError(w, http.StatusNotFound, models.ErrCompetitionNotFound.Error())

	case errors.Is(err, models.ErrSeasonConflict):
		writeError(w, http.StatusConflict, models.ErrSeasonConflict.Error())

	case errors.Is(err, models.ErrSeasonNotEligible):
		writeError(w, http.StatusConflict, models.ErrSeasonNotEligible.Error())

	case errors.Is(err, models.ErrInvalidSeason):
		writeError(w, http.StatusBadRequest, models.ErrInvalidSeason.Error())

	case errors.Is(err, models.ErrInvalidSeasonSource):
		writeError(w, http.StatusBadRequest, models.ErrInvalidSeasonSource.Error())

	default:
		writeError(w, http.StatusInternalServerError, models.ErrInternalServer.Error())
	}
}
