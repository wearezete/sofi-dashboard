ALTER TABLE season_sources
    ADD CONSTRAINT season_sources_season_id_source_key_key
    UNIQUE (season_id, source_key);

DROP INDEX seasons_discovery_due_idx;

ALTER TABLE seasons
    DROP CONSTRAINT seasons_monitoring_schedule_check;

ALTER TABLE seasons
    DROP COLUMN monitoring_enabled,
    DROP COLUMN last_discovery_at,
    DROP COLUMN next_discovery_at,
    DROP COLUMN updated_at;