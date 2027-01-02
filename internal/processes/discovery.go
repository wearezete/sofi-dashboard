package processes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/sofi-io/sofi-dashboard/internal/competition"
	"github.com/sofi-io/sofi-dashboard/internal/models"
	"github.com/sofi-io/sofi-dashboard/internal/repositories"
	"github.com/sofi-io/sofi-dashboard/internal/sources"
)

type SeasonRepository interface {
	ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]models.Season, error)
	ListSources(ctx context.Context, seasonID uuid.UUID) ([]models.SeasonSource, error)
	CompleteDiscovery(ctx context.Context, id uuid.UUID, interval time.Duration) error
	FailDiscovery(ctx context.Context, id uuid.UUID, retryAfter time.Duration) error
}

type TeamService interface {
	// GetBySlug(ctx context.Context, slug string)
	// ListTeamsForSeason(ctx context.Context, seasonID uuid.UUID)
	SaveTeamForSeason(ctx context.Context, seasonID uuid.UUID, team *models.DiscoveryTeam) error
}

type MatchService interface {
	// GetByID(ctx context.Context, id uuid.UUID)
	// ListMatchesForSeason(ctx context.Context, seasonID uuid.UUID)
	SaveMatchForSeason(ctx context.Context, seasonID uuid.UUID, matches *models.DiscoveryMatch) error
}

type Discovery struct {
	seasonRepository SeasonRepository
	teamService      TeamService
	logger           *slog.Logger
}

func NewDiscovery(logger *slog.Logger, seasonRepository *repositories.SeasonRepository, teamService TeamService) *Discovery {
	if logger == nil {
		logger = slog.Default()
	}

	return &Discovery{
		logger:           logger,
		seasonRepository: seasonRepository,
		teamService:      teamService,
	}
}

func (d *Discovery) RunOnce(ctx context.Context) error {
	d.logger.Info("Starting competition discovery...")

	seasons, err := d.seasonRepository.ClaimDue(ctx, 5, 10)
	if err != nil {
		return err
	}

	if len(seasons) <= 0 {
		d.logger.Info("Sem competicoes a serem executadas.")
		return nil
	}

	for _, season := range seasons {
		seasonSource, err := d.processSeason(ctx, season)
		if err != nil {
			d.logger.Error("Failed to process season", "season_id", season.ID, "error", err)
			continue
		}

		discover, err := sources.NewDiscoverer(seasonSource.SourceKey)
		if err != nil {
			d.logger.Error("Failed to create discoverer source", "season_id", season.ID, "source_key", seasonSource.SourceKey, "error", err)
		}

		result, err := discover.DiscoverCompetition(ctx, seasonSource.SourceURL, competition.DiscoveryOptions{})
		if err != nil {
			d.logger.Error("Failed to discover competition", "season_id", season.ID, "source_key", seasonSource.SourceKey, "error", err)
			continue
		}

		if err = d.processTeams(ctx, season.ID, result.Clubs); err != nil {
			d.logger.Error("Failed to process teams", "season_id", season.ID, "error", err)
			continue
		}

		// if err = d.processMatches(ctx, season.ID, result.Matches); err != nil {
		// 	d.logger.Error("Failed to process matches", "season_id", season.ID, "error", err)
		// 	continue
		// }
	}

	return nil
}

func (d *Discovery) processSeason(ctx context.Context, season models.Season) (*models.SeasonSource, error) {
	seasonSources, err := d.seasonRepository.ListSources(ctx, season.ID)
	if err != nil {
		return nil, fmt.Errorf("list season sources: %w", err)
	}

	if len(seasonSources) == 0 {
		return nil, errors.New("season has no registered source")
	}

	if len(seasonSources) > 1 {
		d.logger.Warn("Season has multiple sources; only the first will be processed", "season_id", season.ID, "source_count", len(seasonSources))
	}

	// fmt.Printf("%s, %d teams, %d matches, %d phases\n", oldResult.Competition.Name, len(result.Teams), len(result.Matches), len(result.Phases))

	return &seasonSources[0], nil
}

func (d *Discovery) processTeams(ctx context.Context, seasonID uuid.UUID, teams []models.DiscoveryTeam) error {
	for _, team := range teams {
		if err := d.teamService.SaveTeamForSeason(ctx, seasonID, &team); err != nil {
			d.logger.Error("Failed to save team for season", "season_id", seasonID, "team_name", team.Name, "error", err)
			continue
		}
	}

	return nil
}

// func (d *Discovery) processMatches(ctx context.Context, seasonID uuid.UUID, matches []models.DiscoveryMatch) error {
// 	for _, match := range matches {
// 		if err := d.matchService.SaveMatchForSeason(ctx, seasonID, &match); err != nil {
// 			d.logger.Info("Processing match", "season_id", seasonID, "match_external_id", match)
// 			continue
// 		}
// 	}

// 	return nil
// }
