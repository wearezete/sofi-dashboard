package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type TeamRepository struct {
	db *pgxpool.Pool
}

func NewTeamRepository(db *pgxpool.Pool) *TeamRepository {
	return &TeamRepository{
		db: db,
	}
}

func (r *TeamRepository) Create(ctx context.Context, team models.DiscoveryTeam) error {
	return nil
}

func (r *TeamRepository) GetBySlug(ctx context.Context, slug uuid.UUID) (*models.Team, error) {
	team, err := scanTeam(r.db.QueryRow(ctx, getCompetitionBySlug, slug))

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrTeamNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get team by slug: %s", slug)
	}

	return &team, nil
}

func (r *TeamRepository) SaveForSeason(ctx context.Context, seasonID uuid.UUID, team *models.Team) error {
	if team == nil {
		return fmt.Errorf("team cannot be nil")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	savedTeam, err := scanTeam(tx.QueryRow(ctx, saveTeamForSeasonQuery, team.Name, team.Slug, team.LogoURL))
	if err != nil {
		return fmt.Errorf("failed to save team for season: %w", err)
	}

	_, err = tx.Exec(ctx, createSeasonTeamQuery, seasonID, savedTeam.ID)
	if err != nil {
		return fmt.Errorf("failed to create season team association: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	*team = savedTeam

	return nil
}

func (r *TeamRepository) ListTeams(ctx context.Context, seasonID uuid.UUID) (*[]models.Team, error) {

	return &[]models.Team{}, nil
}
