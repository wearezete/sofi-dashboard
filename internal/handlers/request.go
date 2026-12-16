package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

	"github.com/google/uuid"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

const maxJSONBodySize = 1 << 20 // 1MiB

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		return models.ErrInvalidContentType
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: %w", models.ErrInvalidJSON, err)
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		if err != nil {
			return fmt.Errorf("%w: %w", models.ErrInvalidJSON, err)
		}

		return fmt.Errorf("%w: expected a single JSON value", models.ErrInvalidJSON)
	}

	return nil
}

func writeRequestError(w http.ResponseWriter, err error) {
	var sizeError *http.MaxBytesError

	switch {
	case errors.As(err, &sizeError):
		writeError(
			w,
			http.StatusRequestEntityTooLarge,
			"request body too large",
		)

	case errors.Is(err, models.ErrInvalidContentType):
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			models.ErrInvalidContentType.Error(),
		)

	default:
		writeError(
			w,
			http.StatusBadRequest,
			models.ErrInvalidJSON.Error(),
		)
	}
}

func readPathID(r *http.Request, key string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(key))

	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf(
			"%w: %s",
			models.ErrInvalidID,
			key,
		)
	}

	return id, nil
}
