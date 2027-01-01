package repositories

import "github.com/sofi-io/sofi-dashboard/internal/models"

const teamColumns = `
	id,
	slug,
	name,
	logo_url,
	created_at,
	updated_at
`

const createTeamQuery = `
	INSERT INTO teams (slug, name, logo_url)
	VALUES ($1, $2, $3)
	RETURNING id, slug, name, logo_url, created_at, updated_at
`

const getTeamBySlug = `
	SELECT ` + teamColumns + `
	FROM teams
	WHERE slug = $1
`

const saveTeamForSeasonQuery = `
	INSERT INTO teams (name, slug, logo_url)
	VALUES ($1, $2, $3)
	ON CONFLICT (slug) DO UPDATE SET
		name = EXCLUDED.name,
		logo_url = COALESCE(EXCLUDED.logo_url, teams.logo_url),
		updated_at = NOW()
	RETURNING id, slug, name, logo_url, created_at, updated_at
`

const createSeasonTeamQuery = `
	INSERT INTO season_teams (season_id, team_id)
	VALUES ($1, $2)
	ON CONFLICT (season_id, team_id) DO NOTHING
`

func scanTeam(row rowScanner) (models.Team, error) {
	var team models.Team

	err := row.Scan(
		&team.ID,
		&team.Slug,
		&team.Name,
		&team.LogoURL,
		&team.CreatedAt,
		&team.UpdatedAt,
	)

	return team, err
}
