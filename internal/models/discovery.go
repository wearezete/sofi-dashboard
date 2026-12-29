package models

import "time"

type DiscoveryResult struct {
	Competition DiscoveryCompetition
	Season      DiscoverySeason
	Teams       []DiscoveryTeam
	Phases      []DiscoveryPhase
	Matches     []DiscoveryMatch
}

type DiscoveryCompetition struct {
	Name string
}

type DiscoverySeason struct {
	Name     string
	StartsOn *time.Time
	EndsOn   *time.Time
}

type DiscoveryTeam struct {
	ExternalID string
	Name       string
	ShortName  string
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
