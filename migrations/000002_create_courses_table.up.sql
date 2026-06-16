CREATE TABLE courses (
    id              UUID        PRIMARY KEY,
    provider_id     UUID        NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    title           TEXT        NOT NULL,
    description     TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_courses_provider_id ON courses(provider_id);

-- Configuring RLS
ALTER TABLE courses ENABLE ROW LEVEL SECURITY;

-- Had to research and learn how to correctly implement.
CREATE POLICY courses_provider_isolation ON courses
    USING (provider_id = current_setting('app.current_provider_id', true)::uuid)
    WITH CHECK (provider_id = current_setting('app.current_provider_id', true)::uuid);