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

type Discovery struct {
	seasonRepository SeasonRepository
	logger           *slog.Logger
}

func NewDiscovery(logger *slog.Logger, seasonRepository *repositories.SeasonRepository) *Discovery {
	if logger == nil {
		logger = slog.Default()
	}

	return &Discovery{
		logger:           logger,
		seasonRepository: seasonRepository,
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
		if err := d.processSeason(ctx, season); err != nil {
			d.logger.Error("Failed to process season", "season_id", season.ID, "error", err)
		}
	}

	return nil
}

func (d *Discovery) processSeason(ctx context.Context, season models.Season) error {
	seasonSources, err := d.seasonRepository.ListSources(ctx, season.ID)
	if err != nil {
		return fmt.Errorf("list season sources: %w", err)
	}

	if len(seasonSources) == 0 {
		return errors.New("season has no registered source")
	}

	if len(seasonSources) > 1 {
		d.logger.Warn("Season has multiple sources; only the first will be processed", "season_id", season.ID, "source_count", len(seasonSources))
	}

	source := seasonSources[0]

	discover, err := sources.NewDiscoverer(source.SourceKey)
	if err != nil {
		return fmt.Errorf("discover source error")
	}

	result, err := discover.DiscoverCompetition(ctx, source.SourceURL, competition.DiscoveryOptions{})
	if err != nil {
		return err
	}

	fmt.Printf("Competition %s, %d teams, %d matches, %d phases\n", result.Competition.Name, len(result.Clubs), len(result.Matches), len(result.Phases))

	return nil
}
