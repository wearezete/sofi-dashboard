package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type SeasonRepository struct {
	db *pgxpool.Pool
}

func NewSeasonRepository(db *pgxpool.Pool) *SeasonRepository {
	return &SeasonRepository{
		db: db,
	}
}

func (r *SeasonRepository) Create(ctx context.Context, season *models.Season, source []models.SeasonSource) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	create := *season
	err = tx.QueryRow(ctx, createSeasonQuery,
		create.CompetitionID,
		create.Name,
		create.StartsOn,
		create.EndsOn,
		create.MonitoringEnabled,
	).Scan(&create.ID, &create.CreatedAt, &create.UpdatedAt, &create.NextDiscoveryAt)

	if err != nil {
		return fmt.Errorf("failed to create season: %w", mapSeasonError(err))
	}

	for _, s := range source {
		_, err = tx.Exec(ctx, createSeasonSourceQuery, create.ID, s.SourceKey, s.ExternalID, s.SourceURL)
		if err != nil {
			return fmt.Errorf("failed to create season source %q: %w", s.ExternalID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", mapSeasonError(err))
	}

	*season = create
	return nil
}

func (r *SeasonRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Season, error) {
	season, err := scanSeason(
		r.db.QueryRow(ctx, getSeasonByIDQuery, id),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrSeasonNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get season by ID: %w", mapSeasonError(err))
	}

	return &season, nil
}

func (r *SeasonRepository) ListSources(ctx context.Context, seasonID uuid.UUID) ([]models.SeasonSource, error) {
	rows, err := r.db.Query(ctx, listSeasonSourcesQuery, seasonID)
	if err != nil {
		return nil, fmt.Errorf("failed to list season sources: %w", mapSeasonError(err))
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.SeasonSource, error) {
		var source models.SeasonSource
		err := row.Scan(
			&source.ID,
			&source.SeasonID,
			&source.SourceKey,
			&source.ExternalID,
			&source.SourceURL,
			&source.DiscoveredAt,
		)
		return source, err
	})
}

func (r *SeasonRepository) SetMonitoring(ctx context.Context, id uuid.UUID, enabled bool) error {
	result, err := r.db.Exec(ctx, setSeasonMonitoringQuery, id, enabled)
	if err != nil {
		return fmt.Errorf("failed to set monitoring for season: %w", mapSeasonError(err))
	}

	if result.RowsAffected() == 0 {
		return models.ErrSeasonNotFound
	}

	return nil
}

func (r *SeasonRepository) RequestDiscovery(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Exec(ctx, requestSeasonDiscoveryQuery, id)
	if err != nil {
		return fmt.Errorf("failed to request discovery for season: %w", mapSeasonError(err))
	}

	if result.RowsAffected() == 0 {
		return models.ErrSeasonNotEligible
	}

	return nil
}

func (r *SeasonRepository) ListDue(ctx context.Context, limit int) ([]models.Season, error) {
	rows, err := r.db.Query(ctx, listDueSeasonsQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list due seasons: %w", mapSeasonError(err))
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Season, error) {
		return scanSeason(row)
	})
}

func (r *SeasonRepository) ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]models.Season, error) {
	if limit <= 0 {
		return nil, errors.New("claim limit must be greater than zero")
	}

	if lease <= 0 {
		return nil, errors.New("lease duration must be greater than zero")
	}

	rows, err := r.db.Query(
		ctx,
		claimDueSeasonsQuery,
		limit,
		lease.Seconds(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to claim due seasons: %w", mapSeasonError(err))
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Season, error) {
		return scanSeason(row)
	})
}

func (r *SeasonRepository) CompleteDiscovery(ctx context.Context, id uuid.UUID, interval time.Duration) error {
	result, err := r.db.Exec(
		ctx,
		completeDiscoveryQuery,
		id,
		interval.Seconds(),
	)
	if err != nil {
		return fmt.Errorf("failed to complete discovery: %w", mapSeasonError(err))
	}

	if result.RowsAffected() == 0 {
		return models.ErrSeasonNotFound
	}

	return nil
}

func (r *SeasonRepository) FailDiscovery(ctx context.Context, id uuid.UUID, retryAfter time.Duration) error {
	if retryAfter <= 0 {
		return errors.New("retry duration must be greater than zero")
	}

	result, err := r.db.Exec(
		ctx,
		failDiscoveryQuery,
		id,
		retryAfter.Seconds(),
	)
	if err != nil {
		return fmt.Errorf("failed to schedule discovery retry: %w", mapSeasonError(err))
	}

	if result.RowsAffected() == 0 {
		return models.ErrSeasonNotFound
	}

	return nil
}

func scanSeason(row rowScanner) (models.Season, error) {
	var season models.Season

	err := row.Scan(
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

	return season, err
}

func mapSeasonError(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return errors.Join(models.ErrSeasonConflict, err)

	case "23503":
		if pgErr.ConstraintName == "seasons_competition_id_fkey" {
			return errors.Join(models.ErrCompetitionNotFound, err)
		}
	}

	return err
}
