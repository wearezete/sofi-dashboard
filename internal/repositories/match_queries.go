package repositories

import "github.com/sofi-io/sofi-dashboard/internal/models"

const saveMatchQuery = `
	INSERT INTO matches (
		id,
		season_id,
		home_team_id,
		away_team_id,
		match_date,
		home_score,
		away_score,
		phase,
		round,
		status,
		venue
	)
	VALUES (
		$1, $2, $3, $4, $5,
		$6, $7, $8, $9, $10, $11
	)
	ON CONFLICT (id)
	DO UPDATE SET 
		home_team_id = EXCLUDED.home_team_id,
		away_team_id = EXCLUDED.away_team_id,
		match_date = EXCLUDED.match_date,
		home_score = EXCLUDED.home_score,
		away_score = EXCLUDED.away_score,
		phase = EXCLUDED.phase,
		round = EXCLUDED.round,
		status = EXCLUDED.status,
		venue = EXCLUDED.venue,
		updated_at = NOW()
	RETURNING 
		id,
		season_id,
		home_team_id,
		away_team_id,
		match_date,
		home_score,
		away_score,
		phase,
		round,
		status,
		venue,
		created_at,
		updated_at
`

const saveMatchSourceQuery = `
	INSERT INTO match_sources (match_id, season_source_id, external_id, source_url)
	VALUES $1, $2, $3, $4
	ON CONFLICT (season_source_id, external_id)
	DO UPDATE SET
		match_id = EXCLUDED.match_id,
		source_url = EXCLUDED.source_url,
		discovered_at = NOW(),
		updated_at = NOW()
`

const getMatchSourceQuery = `
	SELECT match_id
	FROM match_sources
	WHERE season_source_id = $1
	  AND external_id = $2
`

func scanMatch(row rowScanner) (models.Match, error) {
	var match models.Match

	err := row.Scan(
		&match.ID,
		&match.SeasonID,
		&match.HomeTeamID,
		&match.AwayTeamID,
		&match.MatchDate,
		&match.HomeScore,
		&match.AwayScore,
		&match.Phase,
		&match.Round,
		&match.Status,
		&match.Venue,
		&match.CreatedAt,
		&match.UpdatedAt,
	)

	return match, err
}

func scanMatchSource(row rowScanner) (models.MatchSource, error) {
	var matchSource models.MatchSource

	err := row.Scan(
		&matchSource.ID,
		&matchSource.MatchID,
		&matchSource.SeasonSourceID,
		&matchSource.ExternalID,
		&matchSource.SourceURL,
		&matchSource.DiscoveredAt,
		&matchSource.CreatedAt,
		&matchSource.UpdatedAt,
	)

	return matchSource, err
}
