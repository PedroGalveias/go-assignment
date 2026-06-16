package db

import (
	"context"
	"course-service/internal/db/repos"
	"course-service/internal/sqlc"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TxManager runs repository operations inside a transac
type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) RunAsProvider(ctx context.Context, providerID string, fn func(container *repos.Container) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback(ctx) // no-op if the transaction is already commited

	if _, err := tx.Exec(
		ctx,
		"SELECT set_config('app.current_provider_id', $1, true)",
		providerID,
	); err != nil {
		return fmt.Errorf("failed to set provider context: %w", err)
	}

	container := repos.NewContainer(sqlc.New(tx))

	if err := fn(container); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commite transaction: %w", err)
	}

	return nil
}
