package cbf

import (
	"os"
	"testing"

	"github.com/sofi-io/sofi-dashboard/internal/models"
)

func TestParseMatches(t *testing.T) {
	content, err := os.ReadFile("../../../club.html")
	if err != nil {
		t.Fatal(err)
	}

	const clubURL = "https://www.cbf.com.br/futebol-brasileiro/times/campeonato-brasileiro/serie-b/2026/20023"

	matches, err := ParseMatches(
		clubURL,
		string(content),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(matches) != 38 {
		t.Fatalf(
			"expected 38 matches, got %d",
			len(matches),
		)
	}

	match := matches[0]

	if match.ExternalID != "833285" {
		t.Errorf("unexpected match ID: %s", match.ExternalID)
	}

	if match.Round != 38 {
		t.Errorf("unexpected round: %d", match.Round)
	}

	if match.HomeScore == nil || *match.HomeScore != 2 {
		t.Error("unexpected home score")
	}

	if match.AwayScore == nil || *match.AwayScore != 1 {
		t.Error("unexpected away score")
	}

	if match.URL == "" {
		t.Error("empty match URL")
	}
}

func TestParseMatchDetails(t *testing.T) {
	content, err := os.ReadFile("../../../match.html")
	if err != nil {
		t.Fatal(err)
	}

	match := models.DiscoveryMatch{
		ExternalID: "833285",
	}

	phases := []models.DiscoveryPhase{
		{
			ExternalID: "2009",
			Name:       "1ª Fase",
			Order:      1,
		},
		{
			ExternalID: "2010",
			Name:       "Playoff de Acesso",
			Order:      2,
		},
	}

	result, err := ParseMatchDetails(
		match,
		phases,
		string(content),
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.PhaseName != "1ª Fase" {
		t.Errorf(
			"unexpected phase name: %s",
			result.PhaseName,
		)
	}

	if len(result.Documents) != 3 {
		t.Fatalf(
			"expected 3 documents, got %d",
			len(result.Documents),
		)
	}

	foundFinancialBulletin := false

	if !foundFinancialBulletin {
		t.Error("financial bulletin not found")
	}
}
