package models

import "time"

type DiscoveryResult struct {
	Season  DiscoverySeason
	Teams   []DiscoveryTeam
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
	URL        string
	HomeTeamID string
	AwayTeamID string
	PhaseName  string
	Round      int
	Date       *time.Time
	Venue      string
	HomeScore  *int
	AwayScore  *int
	Documents  []DiscoveryDocument
}

type DiscoveryDocument struct {
	Name string
	URL  string
}
