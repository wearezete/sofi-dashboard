package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type CompetitionRepository struct {
	db *pgxpool.Pool
}

func NewCompetitionRepository(db *pgxpool.Pool) *CompetitionRepository {
	return &CompetitionRepository{
		db: db,
	}
}

func (r *CompetitionRepository) Create(ctx context.Context, competition *models.Competition, season *models.Season, source *models.SeasonSource) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	competitionQuery := `
        INSERT INTO competitions (slug, name)
        VALUES ($1, $2)
        RETURNING id, slug, name, status, created_at, updated_at
    `

	err = tx.QueryRow(
		ctx,
		competitionQuery,
		competition.Slug,
		competition.Name,
	).Scan(
		&competition.ID,
		&competition.Slug,
		&competition.Name,
		&competition.Status,
		&competition.CreatedAt,
		&competition.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert competition: %w", err)
	}

	seasonQuery := `
        INSERT INTO seasons (competition_id, name, next_discovery_at)
        VALUES ($1, $2, NOW())
        RETURNING id, competition_id, name, starts_on, ends_on,
                  monitoring_enabled, last_discovery_at,
                  next_discovery_at, created_at, updated_at
    `

	err = tx.QueryRow(
		ctx,
		seasonQuery,
		competition.ID,
		season.Name,
	).Scan(
		&season.ID,
		&season.CompetitionID,
		&season.Name,
		&season.StartsOn,
		&season.EndsOn,
		&season.MonitoringEnabled,
		&season.LastDiscoveryAt,
		&season.NextDiscoveryAt,
		&season.CreatedAt,
		&season.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert season: %w", err)
	}

	sourceQuery := `
        INSERT INTO season_sources (
            season_id,
            source_key,
            external_id,
            source_url
        )
        VALUES ($1, $2, $3, $4)
        RETURNING id, season_id, source_key, external_id,
                  source_url, discovered_at
    `

	err = tx.QueryRow(
		ctx,
		sourceQuery,
		season.ID,
		source.SourceKey,
		source.ExternalID,
		source.SourceURL,
	).Scan(
		&source.ID,
		&source.SeasonID,
		&source.SourceKey,
		&source.ExternalID,
		&source.SourceURL,
		&source.DiscoveredAt,
	)
	if err != nil {
		return fmt.Errorf("insert season source: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
