CREATE TABLE video_metadata (
    id              UUID        PRIMARY KEY,
    provider_id     UUID        NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    lesson_id       UUID        NOT NULL UNIQUE REFERENCES lessons(id) ON DELETE CASCADE,
    title           TEXT        NOT NULL,
    description     TEXT,
    file_id         TEXT        NOT NULL,
    subtitle_text   TEXT,
    -- Had to research and learn how to do this since I never used it in the past. Neat stuff.
    subtitle_tsv    TSVECTOR    GENERATED ALWAYS AS (
        to_tsvector('german', COALESCE(subtitle_text, ''))
        ) STORED,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_video_metadata_provider_id     ON video_metadata(provider_id);
-- Note: lesson_id is UNIQUE (one video per lesson), which already creates an index.
-- Had to research and learn how to do this since I never used it in the past.
CREATE INDEX idx_video_metadata_subtitle_tsv    ON video_metadata USING GIN(subtitle_tsv);

-- Configuring RLS
ALTER TABLE video_metadata ENABLE ROW LEVEL SECURITY;
-- Had to research and learn how to correctly implement.
CREATE POLICY video_metadata_provider_isolation ON video_metadata
    USING      (provider_id = current_setting('app.current_provider_id', true)::uuid)
    WITH CHECK (provider_id = current_setting('app.current_provider_id', true)::uuid);