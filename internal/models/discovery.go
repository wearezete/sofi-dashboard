package models

import "time"

type DiscoveryResult struct {
	Season  DiscoverySeason
	Teams   []Team
	Phases  []DiscoveryPhase
	Matches []DiscoveryMatch
}

type DiscoverySeason struct {
	Name     string
	StartsOn *time.Time
	EndsOn   *time.Time
}

type DiscoveryTeam struct {
	ExternalID string
	Name       string
	URL        string
	LogoURL    string
}

type DiscoveryPhase struct {
	ExternalID string
	Name       string
	Order      int
}

type DiscoveryMatch struct {
	ExternalID string
	HomeTeamID string
	AwayTeamID string
	PhaseID    string
	Round      string
	Date       *time.Time
	Status     string
	Venue      string
	HomeScore  *int
	AwayScore  *int
}
