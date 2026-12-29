package repositories

const seasonColumns = `
	id,
	competition_id,
	name,
	starts_on,
	ends_on,
	monitoring_enabled,
	last_discovery_at,
	next_discovery_at,
	created_at,
	updated_at
`

const createSeasonQuery = `
    INSERT INTO seasons (
        competition_id,
        name,
        starts_on,
        ends_on,
        monitoring_enabled,
        next_discovery_at
    )
    VALUES ($1, $2, $3, $4, $5, NOW())
    RETURNING
        id,
        created_at,
        updated_at,
        next_discovery_at
`

const createSeasonSourceQuery = `
	INSERT INTO season_sources (
		season_id,
		source_key,
		external_id,
		source_url
	)
	VALUES ($1, $2, $3, $4)
`

const getSeasonByIDQuery = `
	SELECT ` + seasonColumns + `
	FROM seasons
	WHERE id = $1
`

const listSeasonSourcesQuery = `
	SELECT
		id,
		season_id,
		source_key,
		external_id,
		source_url,
		discovered_at
	FROM season_sources
	WHERE season_id = $1
	ORDER BY discovered_at, id
`

const setSeasonMonitoringQuery = `
	UPDATE seasons
	SET
		monitoring_enabled = $2,
		next_discovery_at = CASE
			WHEN NOT $2 THEN NULL
			WHEN monitoring_enabled THEN next_discovery_at
			ELSE NOW()
		END,
		updated_at = NOW()
	WHERE id = $1
`

const requestSeasonDiscoveryQuery = `
	UPDATE seasons
	SET
		next_discovery_at = NOW(),
		updated_at = NOW()
	WHERE id = $1
	  AND monitoring_enabled = TRUE
`

const listDueSeasonsQuery = `
    SELECT ` + seasonColumns + `
    FROM seasons
    WHERE next_discovery_at IS NOT NULL
      AND next_discovery_at <= NOW()
    ORDER BY next_discovery_at, id
    LIMIT $1
`

const claimDueSeasonsQuery = `
	WITH due AS (
		SELECT id
		FROM seasons
		WHERE next_discovery_at IS NOT NULL
		  AND next_discovery_at <= NOW()
		ORDER BY next_discovery_at, id
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	)
	UPDATE seasons AS s
	SET
		next_discovery_at = NOW() + ($2 * INTERVAL '1 second'),
		updated_at = NOW()
	FROM due
	WHERE s.id = due.id
	RETURNING
		s.id,
		s.competition_id,
		s.name,
		s.starts_on,
		s.ends_on,
		s.monitoring_enabled,
		s.last_discovery_at,
		s.next_discovery_at,
		s.created_at,
		s.updated_at
`

const completeDiscoveryQuery = `
    UPDATE seasons
    SET
        last_discovery_at = NOW(),
        next_discovery_at = CASE
            WHEN monitoring_enabled
                THEN NOW() + ($2 * INTERVAL '1 second')
            ELSE NULL
        END,
        updated_at = NOW()
    WHERE id = $1
`

const failDiscoveryQuery = `
    UPDATE seasons
    SET
        next_discovery_at = NOW() + ($2 * INTERVAL '1 second'),
        updated_at = NOW()
    WHERE id = $1
`
