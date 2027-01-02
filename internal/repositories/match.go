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

type MatchRepository struct {
	db *pgxpool.Pool
}

func NewMatchRepository(db *pgxpool.Pool) *MatchRepository {
	return &MatchRepository{
		db: db,
	}
}

func (r *MatchRepository) SaveForSeason(ctx context.Context, seasonID uuid.UUID, match *models.Match, source models.MatchSource) error {
	if match == nil {
		return fmt.Errorf("match cannot be nil")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	existingMatchID, err := scanMatchSource(tx.QueryRow(ctx, getMatchSourceQuery, source.SeasonSourceID, source.ExternalID))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("failed to get match source: %w", err)
	}

	if err == nil {
		match.ID = existingMatchID.MatchID
	}
	var matchID any
	if match.ID != uuid.Nil {
		matchID = match.ID
	}

	savedMatch, err := scanMatch(tx.QueryRow(
		ctx,
		saveMatchQuery,
		matchID,
		seasonID,
		match.HomeTeamID,
		match.AwayTeamID,
		match.MatchDate,
		match.HomeScore,
		match.AwayScore,
		match.Phase,
		match.Round,
		match.Status,
		match.Venue,
	))
	if err != nil {
		return fmt.Errorf("failed to save match: %w", err)
	}

	_, err = tx.Exec(ctx, saveMatchSourceQuery, savedMatch.ID, source.SeasonSourceID, source.ExternalID, source.SourceURL)
	if err != nil {
		return fmt.Errorf("failed to save match source: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	*match = savedMatch

	return nil
}
