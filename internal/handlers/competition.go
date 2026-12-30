package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type CompetitionService interface {
	Create(ctx context.Context, req models.CompetitionRequest) (*models.Competition, error)
	// List(ctx context.Context) (*[]models.Competition, error)
}

type CompetitionHandler struct {
	service CompetitionService
}

func NewCompetitionHandler(service CompetitionService) *CompetitionHandler {
	return &CompetitionHandler{
		service: service,
	}
}

func (h *CompetitionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/competitions", h.CreateCompetition)
	// mux.HandleFunc("GET /api/competitions", h.ListCompetitions)
}

func (h *CompetitionHandler) CreateCompetition(w http.ResponseWriter, r *http.Request) {
	var req models.CompetitionRequest
	if err := readJSON(w, r, &req); err != nil {
		writeRequestError(w, err)
		return
	}

	competition, err := h.service.Create(r.Context(), req)
	if err != nil {
		writeCompetitionError(w, err)
		return
	}

	w.Header().Set("Location", "api/competition/"+competition.Slug)
	writeJSON(w, http.StatusCreated, competition)
}

// func (h *CompetitionHandler) ListCompetitions(w http.ResponseWriter, r *http.Request) {

// }

func writeCompetitionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrRequiredField):
		writeError(w, http.StatusBadRequest, err.Error())

	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
