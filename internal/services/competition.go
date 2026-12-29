package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/gosimple/slug"

	"github.com/sofi-io/sofi-dashboard/internal/models"
	"github.com/sofi-io/sofi-dashboard/internal/sources"
)

type CompetitionRepository interface {
	Create(ctx context.Context, competition *models.Competition, season *models.Season, source *models.SeasonSource) error
}

type CompetitionService struct {
	repository CompetitionRepository
}

func NewCompetitionService(repository CompetitionRepository) *CompetitionService {
	return &CompetitionService{
		repository: repository,
	}
}

func (s *CompetitionService) Create(ctx context.Context, req models.CompetitionRequest) (*models.Competition, error) {
	if err := validateCompetitionRequest(&req); err != nil {
		return nil, err
	}

	if _, err := sources.NewDiscoverer(req.Source); err != nil {
		return nil, err
	}

	competition := &models.Competition{
		Name: req.Name,
		Slug: slug.Make(req.Name),
	}

	season := &models.Season{
		Name: req.Season,
	}

	source := &models.SeasonSource{
		SourceKey:  req.Source,
		ExternalID: extractExternalID(req.URL),
		SourceURL:  req.URL,
	}

	if source.ExternalID == "" {
		source.ExternalID = req.URL
	}

	if err := s.repository.Create(ctx, competition, season, source); err != nil {
		return nil, fmt.Errorf("create competition: %w", err)
	}

	return competition, nil
}

func validateCompetitionRequest(req *models.CompetitionRequest) error {
	req.Name = strings.TrimSpace(req.Name)
	req.Source = strings.ToLower(strings.TrimSpace(req.Source))
	req.URL = strings.TrimSpace(req.URL)
	req.Season = strings.TrimSpace(req.Season)

	if req.Name == "" {
		return errors.New("competition name is required")
	}

	if req.Source == "" {
		return errors.New("competition source is required")
	}

	if req.URL == "" {
		return errors.New("competition URL is required")
	}

	if req.Season == "" {
		return errors.New("competition season is required")
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return errors.New("invalid competition URL")
	}

	return nil
}

func extractExternalID(rawURL string) string {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return parsedURL.Query().Get("q")
}
