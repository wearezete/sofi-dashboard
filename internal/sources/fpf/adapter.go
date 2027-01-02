package fpf

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

type Adapter struct {
	client *Client
}

func NewAdapter(client *Client) *Adapter {
	return &Adapter{client: client}
}

var canonicalKeySeparator = regexp.MustCompile(`[^a-z0-9]+`)

func makeCanonicalCompetitionKey(source, name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))
	normalized = canonicalKeySeparator.ReplaceAllString(normalized, "-")
	normalized = strings.Trim(normalized, "-")

	return strings.ToLower(source) + ":" + normalized
}

var _ canonical.Discoverer = (*Adapter)(nil)

func (a *Adapter) DiscoverCompetition(ctx context.Context, competitionURL string, options canonical.DiscoveryOptions) (*canonical.Result, error) {
	if a == nil || a.client == nil {
		return nil, fmt.Errorf("FPF adapter client is not initialized")
	}

	discovery, err := a.client.NewDiscoverCompetiton(ctx, competitionURL)
	if err != nil {
		return nil, err
	}

	result := &canonical.Result{
		Clubs:   make([]models.DiscoveryTeam, 0),
		Matches: make([]models.DiscoveryMatch, 0, len(discovery.Matches)),
	}

	result.Clubs = discovery.Teams
	result.Matches = discovery.Matches

	return result, nil
}
