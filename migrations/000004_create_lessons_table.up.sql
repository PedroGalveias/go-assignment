CREATE TABLE lessons (
    id                  UUID        PRIMARY KEY,
    provider_id         UUID        NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    chapter_id          UUID        NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
    title               TEXT        NOT NULL,
    position            INT         NOT NULL DEFAULT 0 CHECK (position >= 0),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_lessons_provider_id ON lessons(provider_id);
CREATE INDEX idx_lessons_chapter_id  ON lessons(chapter_id);

-- Configuring RLS
ALTER TABLE lessons ENABLE ROW LEVEL SECURITY;
-- Had to research and learn how to correctly implement.
CREATE POLICY lessons_provider_isolation ON lessons
    USING      (provider_id = current_setting('app.current_provider_id', true)::uuid)
    WITH CHECK (provider_id = current_setting('app.current_provider_id', true)::uuid);