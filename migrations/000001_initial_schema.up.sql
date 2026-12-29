
-- ============================================================
-- SOFI Dashboard - Initial Schema
-- Version: 000001
-- Database: PostgreSQL
-- ============================================================

-- ============================================================
-- COMPETITIONS
-- ============================================================

CREATE TABLE competitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    slug VARCHAR(150) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'active',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT competitions_status_check
        CHECK (status IN ('active', 'inactive', 'archived'))
);

-- ============================================================
-- SEASONS
-- ============================================================

CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    competition_id UUID NOT NULL
        REFERENCES competitions(id) ON DELETE RESTRICT,

    name VARCHAR(100) NOT NULL,

    starts_on DATE,
    ends_on DATE,

    monitoring_enabled BOOLEAN NOT NULL DEFAULT FALSE,

    last_discovery_at TIMESTAMPTZ,
    next_discovery_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT seasons_competition_name_unique
        UNIQUE (competition_id, name),

    CONSTRAINT seasons_dates_check
        CHECK (
            starts_on IS NULL
            OR ends_on IS NULL
            OR ends_on >= starts_on
        )
);

-- ============================================================
-- SEASON SOURCES
-- ============================================================

CREATE TABLE season_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    season_id UUID NOT NULL
        REFERENCES seasons(id) ON DELETE CASCADE,

    source_key VARCHAR(50) NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    source_url TEXT NOT NULL,

    discovered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT season_sources_identity_unique
        UNIQUE (season_id, source_key, external_id)
);

-- ============================================================
-- TEAMS
-- ============================================================

CREATE TABLE teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    slug VARCHAR(150) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    logo_url TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- SEASON TEAMS
-- ============================================================

CREATE TABLE season_teams (
    season_id UUID NOT NULL
        REFERENCES seasons(id) ON DELETE CASCADE,

    team_id UUID NOT NULL
        REFERENCES teams(id) ON DELETE RESTRICT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (season_id, team_id)
);

-- ============================================================
-- MATCHES
-- ============================================================

CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    season_id UUID NOT NULL
        REFERENCES seasons(id) ON DELETE RESTRICT,

    home_team_id UUID NOT NULL
        REFERENCES teams(id) ON DELETE RESTRICT,

    away_team_id UUID NOT NULL
        REFERENCES teams(id) ON DELETE RESTRICT,

    match_date TIMESTAMPTZ,

    home_score INTEGER,
    away_score INTEGER,

    phase VARCHAR(100),
    round VARCHAR(100),

    status VARCHAR(30) NOT NULL DEFAULT 'scheduled',

    venue VARCHAR(255),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT matches_different_teams_check
        CHECK (home_team_id <> away_team_id),

    CONSTRAINT matches_home_score_check
        CHECK (home_score IS NULL OR home_score >= 0),

    CONSTRAINT matches_away_score_check
        CHECK (away_score IS NULL OR away_score >= 0),

    CONSTRAINT matches_status_check
        CHECK (
            status IN (
                'scheduled',
                'in_progress',
                'completed',
                'postponed',
                'cancelled',
                'abandoned'
            )
        )
);

-- ============================================================
-- MATCH SOURCES
-- ============================================================

CREATE TABLE match_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    match_id UUID NOT NULL
        REFERENCES matches(id) ON DELETE CASCADE,

    season_source_id UUID NOT NULL
        REFERENCES season_sources(id) ON DELETE RESTRICT,

    external_id VARCHAR(255) NOT NULL,
    source_url TEXT,

    discovered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT match_sources_identity_unique
        UNIQUE (season_source_id, external_id)
);

-- ============================================================
-- DOCUMENTS
-- ============================================================

CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    match_id UUID NOT NULL
        REFERENCES matches(id) ON DELETE RESTRICT,

    original_filename VARCHAR(255),
    source_url TEXT NOT NULL,

    download_attempts INTEGER NOT NULL DEFAULT 0,

    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    downloaded_at TIMESTAMPTZ,
    storage_key TEXT,

    last_error TEXT,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    checksum VARCHAR(128),
    content_type VARCHAR(150),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT documents_download_attempts_check
        CHECK (download_attempts >= 0),

    CONSTRAINT documents_status_check
        CHECK (
            status IN (
                'pending',
                'downloading',
                'downloaded',
                'failed'
            )
        ),

    CONSTRAINT documents_downloaded_check
        CHECK (
            status <> 'downloaded'
            OR (downloaded_at IS NOT NULL AND storage_key IS NOT NULL)
        )
);

-- ============================================================
-- EXTRACTIONS
-- ============================================================

CREATE TABLE extractions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    document_id UUID NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,

    extraction_id VARCHAR(255),

    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    raw_result JSONB,
    error_message TEXT,

    submitted_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,

    submission_attempts INTEGER NOT NULL DEFAULT 0,

    last_polled_at TIMESTAMPTZ,
    next_poll_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT extractions_status_check
        CHECK (
            status IN (
                'pending',
                'submitted',
                'processing',
                'completed',
                'failed',
                'cancelled'
            )
        ),

    CONSTRAINT extractions_submission_attempts_check
        CHECK (submission_attempts >= 0),

    CONSTRAINT extractions_completed_check
        CHECK (
            status <> 'completed'
            OR completed_at IS NOT NULL
        )
);

-- ============================================================
-- INDEXES
-- ============================================================

-- Discovery

CREATE INDEX idx_seasons_next_discovery
    ON seasons (next_discovery_at)
    WHERE monitoring_enabled = TRUE;

CREATE INDEX idx_season_sources_season
    ON season_sources (season_id);

-- Season teams

CREATE INDEX idx_season_teams_team
    ON season_teams (team_id);

-- Matches

CREATE INDEX idx_matches_season
    ON matches (season_id);

CREATE INDEX idx_matches_home_team
    ON matches (home_team_id);

CREATE INDEX idx_matches_away_team
    ON matches (away_team_id);

CREATE INDEX idx_matches_season_date
    ON matches (season_id, match_date);

-- Match sources

CREATE INDEX idx_match_sources_match
    ON match_sources (match_id);

-- Downloader

CREATE INDEX idx_documents_download_pending
    ON documents (next_attempt_at, id)
    WHERE status IN ('pending', 'failed');

CREATE INDEX idx_documents_match
    ON documents (match_id);

CREATE UNIQUE INDEX idx_documents_storage_key
    ON documents (storage_key)
    WHERE storage_key IS NOT NULL;

-- Extraction

CREATE INDEX idx_extractions_document
    ON extractions (document_id);

CREATE INDEX idx_extractions_next_poll
    ON extractions (next_poll_at, id)
    WHERE status IN ('submitted', 'processing');

CREATE INDEX idx_extractions_pending
    ON extractions (created_at, id)
    WHERE status = 'pending';

-- Prevent multiple active extraction jobs for one document.

CREATE UNIQUE INDEX idx_extractions_one_active_per_document
    ON extractions (document_id)
    WHERE status IN ('pending', 'submitted', 'processing');

CREATE UNIQUE INDEX idx_extractions_external_id
    ON extractions (extraction_id)
    WHERE extraction_id IS NOT NULL;
