package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/jmoiron/sqlx"
)

type FxRateRepository struct {
	*BaseRepository
}

func NewFxRateRepository(db *sqlx.DB) *FxRateRepository {
	return &FxRateRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *FxRateRepository) GetRate(ctx context.Context, fromCCY, toCCY string) (float64, error) {
	var rate float64
	err := r.Get(ctx, &rate, `
		SELECT rate FROM fx_rates WHERE from_ccy = $1 AND to_ccy = $2
	`, strings.ToUpper(fromCCY), strings.ToUpper(toCCY))
	if errors.Is(err, sql.ErrNoRows) {
		return 0, entity.ErrNotFound
	}
	return rate, err
}

func (r *FxRateRepository) Upsert(ctx context.Context, fromCCY, toCCY string, rate float64) error {
	return r.Exec(ctx, `
		INSERT INTO fx_rates (from_ccy, to_ccy, rate, as_of)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (from_ccy, to_ccy) DO UPDATE SET rate = EXCLUDED.rate, as_of = EXCLUDED.as_of
	`, strings.ToUpper(fromCCY), strings.ToUpper(toCCY), rate, time.Now().UTC())
}

func (r *FxRateRepository) List(ctx context.Context) ([]repository.FxRate, error) {
	type row struct {
		FromCCY string  `db:"from_ccy"`
		ToCCY   string  `db:"to_ccy"`
		Rate    float64 `db:"rate"`
	}
	var rows []row
	if err := r.Select(ctx, &rows, `SELECT from_ccy, to_ccy, rate FROM fx_rates ORDER BY from_ccy, to_ccy`); err != nil {
		return nil, err
	}
	out := make([]repository.FxRate, 0, len(rows))
	for _, r := range rows {
		out = append(out, repository.FxRate{
			FromCCY: strings.TrimSpace(r.FromCCY),
			ToCCY:   strings.TrimSpace(r.ToCCY),
			Rate:    r.Rate,
		})
	}
	return out, nil
}
