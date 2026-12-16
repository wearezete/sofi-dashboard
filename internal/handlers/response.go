package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		slog.Error("encode HTTP response", "error", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if _, err := w.Write(payload); err != nil {
		slog.Debug("write HTTP response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: message})
}
