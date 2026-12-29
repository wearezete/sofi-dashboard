package models

import (
	"time"

	"github.com/google/uuid"
)

type TeamSource struct {
	ID           uuid.UUID `json:"id"`
	TeamID       uuid.UUID `json:"team_id"`
	SourceKey    string    `json:"source_key"`
	ExternalID   string    `json:"external_id"`
	SourceURL    string    `json:"source_url"`
	DiscoveredAt time.Time `json:"discovered_at"`
}
