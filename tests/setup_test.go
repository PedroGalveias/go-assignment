package integration

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"course-service/internal/db"
)

// setupTestDB spins up an ephemeral PostgreSQL, runs all migrations as the
// superuser, and returns a pool + TxManager connected as the RLS-subject
// app_user. The container is torn down automatically when the tests ends.
func setupTestDB(t *testing.T) (*pgxpool.Pool, *db.TxManager) {
	t.Helper()
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:16",
		postgres.WithDatabase("course_service"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	// Run migrations as the superuser (needs DDL + role creation rights).
	superuserDSN, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	m, err := migrate.New("file://"+migrationsDir(t), superuserDSN)
	require.NoError(t, err)
	require.NoError(t, m.Up())

	// Connect as app_user (created by migration 000006, subject to RLS).
	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	appDSN := fmt.Sprintf(
		"postgres://app_user:app_password@%s:%s/course_service?sslmode=disable",
		host, port.Port(),
	)
	pool, err := db.NewPool(ctx, appDSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool, db.NewTxManager(pool)
}

// migrationsDir returns the absolute path to the migrations directory,
// computed relative to this tests file.
func migrationsDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Join(filepath.Dir(thisFile), "..", "migrations")
}

// seedProvider inserts a provider row directly (the providers table has no RLS)
// and returns its id.
func seedProvider(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	id := uuid.NewString()
	_, err := pool.Exec(context.Background(),
		"INSERT INTO providers (id, name) VALUES ($1, $2)", id, name)
	require.NoError(t, err)
	return id
}
