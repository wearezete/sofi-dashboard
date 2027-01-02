package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type TeamRepository interface {
	GetBySlug(ctx context.Context, seasonID uuid.UUID) (*models.Team, error)
	SaveForSeason(ctx context.Context, seasonID uuid.UUID, team *models.Team) error
}

type TeamService struct {
	repository TeamRepository
}

func NewTeamService(repository TeamRepository) *TeamService {
	return &TeamService{
		repository: repository,
	}
}

func (s *TeamService) SaveTeamForSeason(ctx context.Context, seasonID uuid.UUID, team *models.DiscoveryTeam) (*models.Team, error) {
	if seasonID == uuid.Nil {
		return nil, fmt.Errorf("%w: SeasonID is required", models.ErrInvalidSeason)
	}

	t, err := normalizeTeam(*team)
	if err != nil {
		return nil, fmt.Errorf("failed normalize team")
	}

	if err = s.repository.SaveForSeason(ctx, seasonID, t); err != nil {
		return nil, fmt.Errorf("failed to save team for season: %w", err)
	}

	return t, nil
}

func validateTeam(team models.DiscoveryTeam) error {
	if team.ExternalID == "" {
		return fmt.Errorf("%w: team external id is required", models.ErrInvalidTeam)
	}

	if team.Name == "" {
		return fmt.Errorf("%w: team name is required", models.ErrInvalidTeam)
	}

	return nil
}

func normalizeTeam(team models.DiscoveryTeam) (*models.Team, error) {
	if err := validateTeam(team); err != nil {
		return nil, err
	}

	return &models.Team{
		Slug:    slug.Make(team.Name),
		Name:    team.Name,
		LogoURL: team.LogoURL,
	}, nil
}
