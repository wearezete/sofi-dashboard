package services

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type SeasonRepository interface {
	Create(ctx context.Context, season *models.Season, sources []models.SeasonSource) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Season, error)
	ListSources(ctx context.Context, id uuid.UUID) ([]models.SeasonSource, error)
	SetMonitoring(ctx context.Context, id uuid.UUID, enabled bool) error
	RequestDiscovery(ctx context.Context, id uuid.UUID) error
	ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]models.Season, error)
	CompleteDiscovery(ctx context.Context, id uuid.UUID, interval time.Duration) error
	FailDiscovery(ctx context.Context, id uuid.UUID, retryAfter time.Duration) error
}

type SeasonService struct {
	repository SeasonRepository
}

func NewSeasonService(repository SeasonRepository) *SeasonService {
	return &SeasonService{
		repository: repository,
	}
}

func (s *SeasonService) Create(ctx context.Context, season models.Season, sources []models.SeasonSource) (*models.Season, error) {
	season.Name = strings.TrimSpace(season.Name)

	if err := validateSeason(season); err != nil {
		return nil, err
	}

	normalizedSources, err := normalizeSeasonSources(sources)
	if err != nil {
		return nil, err
	}

	if season.MonitoringEnabled && len(normalizedSources) == 0 {
		return nil, fmt.Errorf("%w: monitoring requires at least one source", models.ErrInvalidSeason)
	}

	if err := s.repository.Create(ctx, &season, normalizedSources); err != nil {
		return nil, fmt.Errorf("create season: %w", err)
	}

	return &season, nil
}

func (s *SeasonService) GetByID(ctx context.Context, id uuid.UUID) (*models.Season, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w: ID is required", models.ErrInvalidSeason)
	}

	return s.repository.GetByID(ctx, id)
}

func (s *SeasonService) ListSources(ctx context.Context, seasonID uuid.UUID) ([]models.SeasonSource, error) {
	if seasonID == uuid.Nil {
		return nil, fmt.Errorf("%w: ID is required", models.ErrInvalidSeason)
	}

	if _, err := s.repository.GetByID(ctx, seasonID); err != nil {
		return nil, fmt.Errorf("get season: %w", err)
	}

	sources, err := s.repository.ListSources(ctx, seasonID)
	if err != nil {
		return nil, fmt.Errorf("list season sources: %w", err)
	}

	if sources == nil {
		sources = []models.SeasonSource{}
	}

	return sources, nil
}

func (s *SeasonService) SetMonitoring(ctx context.Context, id uuid.UUID, enabled bool) error {
	if id == uuid.Nil {
		return fmt.Errorf("%w: ID is required", models.ErrInvalidSeason)
	}

	if enabled {
		_, err := s.repository.GetByID(ctx, id)
		if err != nil {
			return err
		}

		sources, err := s.repository.ListSources(ctx, id)
		if err != nil {
			return fmt.Errorf("list season sources: %w", err)
		}

		if len(sources) == 0 {
			return fmt.Errorf("%w: monitoring requires at least one source", models.ErrInvalidSeason)
		}
	}

	return s.repository.SetMonitoring(ctx, id, enabled)
}

func (s *SeasonService) RequestDiscovery(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("%w: ID is required", models.ErrInvalidSeason)
	}

	return s.repository.RequestDiscovery(ctx, id)
}

func (s *SeasonService) CreateFromRequest(ctx context.Context, req models.CreateSeasonRequest) (*models.Season, error) {
	startsOn, err := parseDate(req.StartsOn)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid starts_on", models.ErrInvalidSeason)
	}

	endsOn, err := parseDate(req.EndsOn)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid ends_on", models.ErrInvalidSeason)
	}

	season := models.Season{
		CompetitionID:     req.CompetitionID,
		Name:              req.Name,
		StartsOn:          startsOn,
		EndsOn:            endsOn,
		MonitoringEnabled: req.MonitoringEnabled,
	}

	sources := make([]models.SeasonSource, 0, len(req.Sources))

	for _, source := range req.Sources {
		sources = append(sources, models.SeasonSource{
			SourceKey:  source.SourceKey,
			ExternalID: source.ExternalID,
			SourceURL:  source.SourceURL,
		})
	}

	return s.Create(ctx, season, sources)
}

func validateSeason(season models.Season) error {
	if season.CompetitionID == uuid.Nil {
		return fmt.Errorf("%w: competition ID is required", models.ErrInvalidSeason)
	}

	if season.Name == "" {
		return fmt.Errorf("%w: name is required", models.ErrInvalidSeason)
	}

	if season.StartsOn != nil && season.EndsOn != nil && season.EndsOn.Before(*season.StartsOn) {
		return fmt.Errorf("%w: end date precedes start date", models.ErrInvalidSeason)
	}

	return nil
}

func normalizeSeasonSources(sources []models.SeasonSource) ([]models.SeasonSource, error) {
	normalized := make([]models.SeasonSource, 0, len(sources))

	type sourceIdentity struct {
		Key        string
		ExternalID string
	}

	seen := make(map[sourceIdentity]struct{})

	for _, s := range sources {
		s.SourceKey = strings.ToLower(strings.TrimSpace(s.SourceKey))
		s.ExternalID = strings.TrimSpace(s.ExternalID)
		s.SourceURL = strings.TrimSpace(s.SourceURL)

		if err := validateSeasonSource(s); err != nil {
			return nil, err
		}

		identity := sourceIdentity{
			Key:        s.SourceKey,
			ExternalID: s.ExternalID,
		}

		if _, exists := seen[identity]; exists {
			return nil, fmt.Errorf("%w: duplicate source %s:%s", models.ErrInvalidSeasonSource, s.SourceKey, s.ExternalID)
		}

		seen[identity] = struct{}{}

		normalized = append(normalized, s)
	}

	return normalized, nil
}

func validateSeasonSource(source models.SeasonSource) error {
	if source.SourceKey == "" {
		return fmt.Errorf("%w: source key is required", models.ErrInvalidSeasonSource)
	}

	if source.ExternalID == "" {
		return fmt.Errorf("%w: external ID is required", models.ErrInvalidSeasonSource)
	}

	parsed, err := url.Parse(source.SourceURL)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%w: invalid source URL", models.ErrInvalidSeasonSource)
	}

	return nil
}

func parseDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	date, err := time.Parse(time.DateOnly, *value)
	if err != nil {
		return nil, err
	}

	return &date, nil
}
