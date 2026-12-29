CREATE TABLE team_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    source_key VARCHAR(50) NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    source_url TEXT,
    discovered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT team_sources_source_external_unique
        UNIQUE (source_key, external_id)
);

CREATE INDEX idx_team_sources_team
    ON team_sources(team_id);