package fcf

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"
	"github.com/sofi-io/sofi-dashboard/internal/models"
)

const (
	sourceName = "fcf"
	baseURL    = "https://www.futebolcearense.com.br"
	apiURL     = baseURL + "/2023/api/v2/"
)

var roundPattern = regexp.MustCompile(`^\s*(\d+)`)

func ParseCompetition(competitionURL string, rawJSON string) (canonical.Competition, error) {
	var items []championshipResponse
	if err := json.Unmarshal([]byte(rawJSON), &items); err != nil {
		return canonical.Competition{}, fmt.Errorf(
			"failed to parse competition JSON: %w",
			err,
		)
	}

	if len(items) != 1 {
		return canonical.Competition{}, fmt.Errorf(
			"expected one competition, got %d", len(items),
		)
	}

	item := items[0]

	if item.ID <= 0 || strings.TrimSpace(item.Championship) == "" {
		return canonical.Competition{}, fmt.Errorf(
			"invalid FCF competition",
		)
	}

	start, err := time.Parse("2006-01-02", item.Start)
	if err != nil {
		return canonical.Competition{}, fmt.Errorf(
			"invalid FCF competition start date: %w",
			err,
		)
	}

	name := strings.TrimSpace(item.Championship)
	// category := strings.TrimSpace(item.Category.Category)
	if strings.HasPrefix(strings.ToLower(name), "cearense") {
		name = "Cearense Série A"
	}

	key := strings.ToLower(name)
	key = strings.Join(strings.Fields(key), "-")
	key = strings.ReplaceAll(key, "é", "e")
	key = strings.ReplaceAll(key, "ç", "c")

	return canonical.Competition{
		Source:       sourceName,
		ExternalID:   strconv.Itoa(item.ID),
		CanonicalKey: key,
		Name:         name,
		Season:       strconv.Itoa(start.Year()),
		URL:          competitionURL,
	}, nil
}

func ParsePhases(rawJSON string) ([]models.DiscoveryPhase, error) {
	var items []phaseResponse
	if err := json.Unmarshal([]byte(rawJSON), &items); err != nil {
		return nil, fmt.Errorf(
			"failed to parse phases JSON: %w",
			err,
		)
	}

	phases := make([]models.DiscoveryPhase, 0, len(items))
	seen := make(map[int]struct{})

	for _, item := range items {
		if item.ID <= 0 || strings.TrimSpace(item.Phase) == "" {
			return nil, fmt.Errorf(
				"invalid FCF phase",
			)
		}

		if _, exists := seen[item.ID]; exists {
			continue
		}
		seen[item.ID] = struct{}{}

		phases = append(phases, models.DiscoveryPhase{
			ExternalID: strconv.Itoa(item.ID),
			Name:       strings.TrimSpace(item.Phase),
			Order:      len(phases) + 1,
		})
	}

	if len(phases) == 0 {
		return nil, fmt.Errorf(
			"no valid FCF phases found",
		)
	}

	return phases, nil
}

func ParseClubs(rounds []roundResponse) ([]models.DiscoveryTeam, error) {
	clubs := make([]models.DiscoveryTeam, 0)
	seen := make(map[int]struct{})

	for _, round := range rounds {
		for _, match := range round.Games {
			teams := []clubResponse{match.HomeTeam, match.AwayTeam}

			for _, team := range teams {
				if team.ID <= 0 {
					return nil, fmt.Errorf(
						"invalid FCF club",
					)
				}

				if _, exists := seen[team.ID]; exists {
					continue
				}

				name := strings.TrimSpace(team.Club)
				if name == "" {
					name = strings.TrimSpace(team.FullName)
				}

				if name == "" {
					return nil, fmt.Errorf(
						"missing club name for ID %d", team.ID,
					)
				}

				var logoURL string
				if team.Logo != "" {
					logoURL = baseURL + "/" + strings.TrimLeft(team.Logo, "/")
				}

				clubs = append(clubs, models.DiscoveryTeam{
					ExternalID: strconv.Itoa(team.ID),
					Name:       name,
					LogoURL:    logoURL,
				})

				seen[team.ID] = struct{}{}
			}
		}
	}

	if len(clubs) == 0 {
		return nil, fmt.Errorf(
			"no valid FCF clubs found",
		)
	}

	return clubs, nil
}

func ParseMatches(rounds []roundResponse, phase models.DiscoveryPhase) ([]models.DiscoveryMatch, error) {
	matches := make([]models.DiscoveryMatch, 0)
	seen := make(map[int]struct{})

	for _, round := range rounds {
		roundNumber := 0

		if parts := roundPattern.FindStringSubmatch(round.Round.Round); len(parts) == 2 {
			roundNumber, _ = strconv.Atoi(parts[1])
		}

		for _, item := range round.Games {
			if item.ID <= 0 {
				return nil, fmt.Errorf(
					"invalid FCF match ID: %d",
					item.ID,
				)
			}

			if _, exists := seen[item.ID]; exists {
				continue
			}

			if item.HomeTeam.ID <= 0 || item.AwayTeam.ID <= 0 || item.HomeTeam.ID == item.AwayTeam.ID {
				return nil, fmt.Errorf(
					"invalid FCF match teams for match ID %d",
					item.ID,
				)
			}

			matchID := strconv.Itoa(item.ID)

			if item.DateTime != "" {
				_, err := time.Parse("2006-01-02 15:04:05", item.DateTime)
				if err != nil {
					return nil, fmt.Errorf(
						"invalid FCF match date for match ID %d: %w",
						item.ID,
						err,
					)
				}
			}

			venue := strings.TrimSpace(item.Stadium.Nickname)
			if venue == "" {
				venue = strings.TrimSpace(item.Stadium.Stadium)
			}

			documents, err := ParseDocuments(item)
			if err != nil {
				return nil, fmt.Errorf("parse documents for FCF match ID %d: %w", item.ID, err)
			}

			matches = append(matches, models.DiscoveryMatch{
				ExternalID: matchID,
				URL:        baseURL + "/2023/partida.asp?id=" + matchID,
				PhaseName:  phase.Name,
				Round:      roundNumber,
				Venue:      venue,
				HomeTeamID: strconv.Itoa(item.HomeTeam.ID),
				AwayTeamID: strconv.Itoa(item.AwayTeam.ID),
				HomeScore:  item.HomeScore,
				AwayScore:  item.AwayScore,
				Documents:  documents,
			})

			seen[item.ID] = struct{}{}
		}
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf(
			"no valid FCF matches found",
		)
	}

	return matches, nil
}

func ParseDocuments(match matchResponse) ([]models.DiscoveryDocument, error) {
	documents := make([]models.DiscoveryDocument, 0)
	if file := strings.TrimSpace(match.DocumentBordero); file != "" {
		documents = append(documents, models.DiscoveryDocument{
			Name: string(canonical.DocumentFinancialBulletin),
			URL:  baseURL + "/" + strings.TrimLeft(file, "/"),
		})
	}

	if file := strings.TrimSpace(match.DocumentSummary); file != "" {
		documents = append(documents, models.DiscoveryDocument{
			Name: string(canonical.DocumentMatchSummary),
			URL:  baseURL + "/" + strings.TrimLeft(file, "/"),
		})
	} else if match.CBFCode != "" && match.HomeScore != nil && match.AwayScore != nil {
		date, err := time.Parse("2006-01-02 15:04:05", match.DateTime)
		if err != nil {
			summaryURL := fmt.Sprintf(
				"https://conteudo.cbf.com.br/federacoes/26/sumulas/%d/%s.pdf",
				date.Year(),
				url.PathEscape(match.CBFCode),
			)

			documents = append(documents, models.DiscoveryDocument{
				Name: string(canonical.DocumentMatchSummary),
				URL:  summaryURL,
			})
		}
	}

	return documents, nil
}
