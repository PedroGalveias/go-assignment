CREATE TABLE chapters (
                          id                UUID        PRIMARY KEY,
                          provider_id       UUID        NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
                          course_id         UUID        NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
                          parent_chapter_id UUID        REFERENCES chapters(id) ON DELETE CASCADE,
                          title             TEXT        NOT NULL,
                          position          INT         NOT NULL DEFAULT 0 CHECK (position >= 0),
                          created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                          updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_chapters_provider_id       ON chapters(provider_id);
CREATE INDEX idx_chapters_course_id         ON chapters(course_id);
CREATE INDEX idx_chapters_parent_chapter_id ON chapters(parent_chapter_id);

-- Configuring RLS
ALTER TABLE chapters ENABLE ROW LEVEL SECURITY;

-- Had to research and learn how to correctly implement.
CREATE POLICY chapters_provider_isolation ON chapters
    USING      (provider_id = current_setting('app.current_provider_id', true)::uuid)
    WITH CHECK (provider_id = current_setting('app.current_provider_id', true)::uuid);