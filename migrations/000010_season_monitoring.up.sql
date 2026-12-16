ALTER TABLE seasons
    ADD COLUMN monitoring_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN last_discovery_at TIMESTAMPTZ,
    ADD COLUMN next_discovery_at TIMESTAMPTZ,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE seasons
    ADD CONSTRAINT seasons_monitoring_schedule_check
    CHECK (
        NOT monitoring_enabled
        OR next_discovery_at IS NOT NULL
    );

CREATE INDEX seasons_discovery_due_idx
    ON seasons (next_discovery_at)
    WHERE monitoring_enabled = TRUE;

ALTER TABLE season_sources
    DROP CONSTRAINT season_sources_season_id_source_key_key;ALTER TABLE seasons
    ADD COLUMN monitoring_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN last_discovery_at TIMESTAMPTZ,
    ADD COLUMN next_discovery_at TIMESTAMPTZ,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE seasons
    ADD CONSTRAINT seasons_monitoring_schedule_check
    CHECK (
        NOT monitoring_enabled
        OR next_discovery_at IS NOT NULL
    );

CREATE INDEX seasons_discovery_due_idx
    ON seasons (next_discovery_at)
    WHERE monitoring_enabled = TRUE;

ALTER TABLE season_sources
    DROP CONSTRAINT season_sources_season_id_source_key_key;