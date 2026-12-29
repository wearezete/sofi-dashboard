package httpapi

import (
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/handlers"
)

func NewRouter(competition *handlers.CompetitionHandler, admin func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	competition.RegisterRoutes(mux)
	// season.RegisterRoutes(mux, admin)

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
