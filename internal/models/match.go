package models

import (
	"time"

	"github.com/google/uuid"
)

type MatchStatus string

const (
	MatchScheduled MatchStatus = "scheduled"
	MatchCompleted MatchStatus = "completed"
	MatchPostponed MatchStatus = "postponed"
	MatchCancelled MatchStatus = "cancelled"
	MatchPending   MatchStatus = "in_progress"
)

type Match struct {
	ID         uuid.UUID  `json:"id"`
	SeasonID   uuid.UUID  `json:"season_id"`
	HomeTeamID uuid.UUID  `json:"home_team_id"`
	AwayTeamID uuid.UUID  `json:"away_team_id"`
	MatchDate  *time.Time `json:"match_date"`
	HomeScore  *int       `json:"home_score"`
	AwayScore  *int       `json:"away_score"`
	Phase      string     `json:"phase"`
	Round      string     `json:"round"`
	Status     string     `json:"status"`
	Venue      string     `json:"venue"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type MatchSource struct {
	ID             uuid.UUID `json:"id"`
	MatchID        uuid.UUID `json:"match_id"`
	SeasonSourceID uuid.UUID `json:"season_source_id"`
	ExternalID     string    `json:"external_url"`
	SourceURL      string    `json:"source_url"`
	DiscoveredAt   time.Time `json:"discovered_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
