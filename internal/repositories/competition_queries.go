package repositories

import "github.com/sofi-io/sofi-dashboard/internal/models"

const competitionColumns = `
	id,
	slug,
	name,
	status,
	created_at,
	updated_at
`

const createCompetitionQuery = `
	INSERT INTO competitions (slug, name)
	VALUES ($1, $2)
	RETURNING id, slug, name, status, created_at, updated_at
`

const getCompetitionBySlug = `
	SELECT ` + competitionColumns + `
	FROM competitions
	WHERE slug = $1
`

func scanCompetition(row rowScanner) (models.Competition, error) {
	var competition models.Competition

	err := row.Scan(
		&competition.ID,
		&competition.Slug,
		&competition.Name,
		&competition.Status,
		&competition.CreatedAt,
		&competition.UpdatedAt,
	)

	return competition, err
}
