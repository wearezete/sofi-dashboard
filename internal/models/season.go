package models

import (
	"time"

	"github.com/google/uuid"
)

type Season struct {
	ID                uuid.UUID  `json:"id"`
	CompetitionID     uuid.UUID  `json:"competition_id"`
	Name              string     `json:"name"`
	StartsOn          *time.Time `json:"starts_on"`
	EndsOn            *time.Time `json:"ends_on"`
	MonitoringEnabled bool       `json:"monitoring_enabled"`
	LastDiscoveryAt   *time.Time `json:"last_discovery_at"`
	NextDiscoveryAt   *time.Time `json:"next_discovery_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SeasonSource struct {
	ID           uuid.UUID `json:"id"`
	SeasonID     uuid.UUID `json:"season_id"`
	SourceKey    string    `json:"source_key"`
	ExternalID   string    `json:"external_id"`
	SourceURL    string    `json:"source_url"`
	DiscoveredAt time.Time `json:"discovered_at"`
}
