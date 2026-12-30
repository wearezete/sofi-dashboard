package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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

	c, err := scanCompetition(tx.QueryRow(ctx, getCompetitionBySlug, competition.Slug))
	if errors.Is(err, models.ErrCompetitionNotFound) {
		// Create competition
		c, err = scanCompetition(tx.QueryRow(ctx, createCompetitionQuery, competition.Slug, competition.Name))
		if err != nil {
			return fmt.Errorf("insert competition: %w", err)
		}
	}

	if err != nil {
		return fmt.Errorf("Nao sei qual erro competition: %w", err)
	}

	// Create season
	s, err := scanSeason(tx.QueryRow(ctx, createSeasonQuery, c.ID, season.Name))
	if err != nil {
		return fmt.Errorf("insert season: %w", err)
	}

	// Create season source
	_, err = scanSeasonSource(tx.QueryRow(ctx, createSeasonSourceQuery, s.ID, source.SourceKey, source.ExternalID, source.SourceURL))
	if err != nil {
		return fmt.Errorf("insert season source: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *CompetitionRepository) GetBySlug(ctx context.Context, slug string) (*models.Competition, error) {
	competition, err := scanCompetition(
		r.db.QueryRow(ctx, getCompetitionBySlug, slug),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrCompetitionNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get competition %s", slug)
	}

	return &competition, nil
}
