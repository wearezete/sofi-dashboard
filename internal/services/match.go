package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type MatchRepository interface {
	SaveForSeason(ctx context.Context, seasonID uuid.UUID, match *models.Match, source models.MatchSource) error
}

type MatchService struct {
	repository MatchRepository
}

func NewMatchService(repository MatchRepository) *MatchService {
	return &MatchService{
		repository: repository,
	}
}

func (s *MatchService) SaveTeamForSeason(ctx context.Context, seasonID uuid.UUID, match *models.DiscoveryMatch) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	parsedMatch, err := s.parseToMatch(seasonID, match)
	if err != nil {
		return fmt.Errorf("failed parsed match %w:", err)
	}

	// if err = s.repository.SaveForSeason(ctx, seasonID, parsedMatch, )
	return nil
}

func (s *MatchService) parseToMatch(seasonID uuid.UUID, match *models.DiscoveryMatch) (*models.Match, error) {
	if match == nil {
		return nil, fmt.Errorf("Match is required")
	}

	var parsedMatch = &models.Match{
		SeasonID:   seasonID,
		HomeTeamID: match.HomeTeamID,
		AwayTeamID: match.AwayTeamID,
		Phase:      match.PhaseName,
		Round:      string(match.Round),
		MatchDate:  match.Date,
		Venue:      match.Venue,
		HomeScore:  match.HomeScore,
		AwayScore:  match.AwayScore,
	}
	// Set match status
	if match.Date != nil && match.Date.After(time.Now()) {
		parsedMatch.Status = models.MatchScheduled
	} else if match.Date != nil && match.Date.Before(time.Now()) && match.HomeScore != nil && match.AwayScore != nil {
		parsedMatch.Status = models.MatchCompleted
	} else if match.Date != nil && match.Date.Before(time.Now()) && (match.HomeScore == nil || match.AwayScore == nil) {
		parsedMatch.Status = models.MatchPending
	} else {
		parsedMatch.Status = models.MatchPostponed
	}
}

// ExternalID string
// URL        string
// HomeTeamID string
// AwayTeamID string
// PhaseName  string
// Round      int
// Date       *time.Time
// Venue      string
// HomeScore  *int
// AwayScore  *int
// Documents  []DiscoveryDocument
