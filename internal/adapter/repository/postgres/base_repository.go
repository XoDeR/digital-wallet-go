package postgres

import (
	"context"

	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/jmoiron/sqlx"
)

type BaseRepository struct {
	db *sqlx.DB
}

func NewBaseRepository(db *sqlx.DB) *BaseRepository {
	return &BaseRepository{db: db}
}

func (r *BaseRepository) getExecutor(ctx context.Context) sqlx.ExtContext {
	if tx, ok := database.GetTx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *BaseRepository) Get(ctx context.Context, dest any, query string, args ...any) error {
	return sqlx.GetContext(ctx, r.getExecutor(ctx), dest, query, args...)
}

func (r *BaseRepository) Select(ctx context.Context, dest any, query string, args ...any) error {
	return sqlx.SelectContext(ctx, r.getExecutor(ctx), dest, query, args...)
}

func (r *BaseRepository) Exec(ctx context.Context, query string, args ...any) error {
	_, err := r.getExecutor(ctx).ExecContext(ctx, query, args...)
	return err
}

func (r *BaseRepository) GetDB() *sqlx.DB {
	return r.db
}
