-- A separate `app_role` is necessary because RLS is bypassed by a superuser and by the table owner.
-- So the application itself needs to have a separate role (e.g., compared to the role used when running migrations)
--      to be subjected to RLS.
DO $$
    BEGIN
        IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'app_user') THEN
            CREATE ROLE app_user LOGIN PASSWORD 'app_password';
        END IF;
    END
$$;

GRANT USAGE ON SCHEMA public TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_user;