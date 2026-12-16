package models

import "github.com/google/uuid"

type CreateSeasonRequest struct {
	CompetitionID     uuid.UUID             `json:"competition_id"`
	Name              string                `json:"name"`
	StartsOn          *string               `json:"starts_on"`
	EndsOn            *string               `json:"ends_on"`
	MonitoringEnabled bool                  `json:"monitoring_enabled"`
	Sources           []SeasonSourceRequest `json:"sources"`
}

type SeasonSourceRequest struct {
	SourceKey  string `json:"source_key"`
	ExternalID string `json:"external_id"`
	SourceURL  string `json:"source_url"`
}

type SetMonitoringRequest struct {
	Enabled *bool `json:"enabled"`
}
