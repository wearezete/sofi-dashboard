package processes

import (
	"context"
	"log/slog"

	"github.com/sofi-io/sofi-dashboard/internal/repositories"
)

type Discovery struct {
	seasonRepository *repositories.SeasonRepository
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

	seasons, err := d.seasonRepository.ListDue(ctx, 1)
	if err != nil {
		return err
	}

	if len(seasons) > 0 {
		d.logger.Info("Existe competicoes a serem executadas.")
	}

	return nil
}
