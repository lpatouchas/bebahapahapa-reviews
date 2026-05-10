CREATE TABLE subjects (
    id UUID PRIMARY KEY,
    type VARCHAR(32) NOT NULL,
    provider VARCHAR(64),
    external_id VARCHAR(256),
    display_name VARCHAR(512) NOT NULL,
    category VARCHAR(256),
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX uniq_subjects_external
    ON subjects (type, provider, external_id)
    WHERE provider IS NOT NULL AND external_id IS NOT NULL;

CREATE INDEX idx_subjects_type ON subjects (type);

CREATE INDEX idx_subjects_category ON subjects (category) WHERE category IS NOT NULL;
