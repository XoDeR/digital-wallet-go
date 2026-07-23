package repository

import "context"

type FxRateRepository interface {
	GetRate(ctx context.Context, fromCCY, toCCY string) (float64, error)
	Upsert(ctx context.Context, fromCCY, toCCY string, rate float64) error
	List(ctx context.Context) ([]FxRate, error)
}

type FxRate struct {
	FromCCY string
	ToCCY   string
	Rate    float64
}
