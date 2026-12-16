package httpapi

import (
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/handlers"
)

func NewRouter(season *handlers.SeasonHandler, admin func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	season.RegisterRoutes(mux, admin)

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
