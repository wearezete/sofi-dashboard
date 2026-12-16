package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

func RequireAdmin(token string) (func(http.Handler) http.Handler, error) {
	if len(strings.TrimSpace(token)) < 32 {
		return nil, models.ErrInvalidAdminToken
	}

	expected := sha256.Sum256([]byte(token))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				scheme, credentials, ok := strings.Cut(r.Header.Get("Authorization"), " ")
				if !ok || !strings.EqualFold(scheme, "Bearer") || credentials == "" {
					writeUnauthorized(w)
					return
				}

				actual := sha256.Sum256([]byte(credentials))
				if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
					writeUnauthorized(w)
					return
				}

				next.ServeHTTP(w, r)
			},
		)
	}, nil
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("WWW-Authenticate", `Bearer realm="admin"`)
	w.WriteHeader(http.StatusUnauthorized)

	_ = json.NewEncoder(w).Encode(
		models.ErrorResponse{Error: models.ErrUnauthorized.Error()},
	)
}

func RecoverPanic(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				defer func() {
					if recovered := recover(); recovered != nil {
						if recovered == http.ErrAbortHandler {
							panic(recovered)
						}

						logger.ErrorContext(
							r.Context(),
							"HTTP handler panic",
							"method", r.Method,
							"path", r.URL.Path,
							"panic", recovered,
							"stack", string(debug.Stack()),
						)

						panic(http.ErrAbortHandler)
					}
				}()

				next.ServeHTTP(w, r)
			},
		)
	}
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				startedAt := time.Now()
				completed := false

				defer func() {
					logger.InfoContext(
						r.Context(),
						"http request",
						"method", r.Method,
						"path", r.URL.Path,
						"duration", time.Since(startedAt).String(),
						"completed", completed,
					)
				}()

				next.ServeHTTP(w, r)
				completed = true
			},
		)
	}
}
