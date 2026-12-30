package httpapi

import (
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/handlers"
)

func NewRouter(competition *handlers.CompetitionHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	competition.RegisterRoutes(mux)

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
