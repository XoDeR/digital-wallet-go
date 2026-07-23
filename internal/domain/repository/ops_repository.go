package repository

import (
	"context"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type CurrencyTotal struct {
	Currency    string
	DebitTotal  int64
	CreditTotal int64
}

type ReconciliationRepository interface {
	CurrencyTotals(ctx context.Context) ([]CurrencyTotal, error)
	UnbalancedTransactionCount(ctx context.Context) (int, error)
	SaveRun(ctx context.Context, run *entity.ReconciliationRun) error
	ListRuns(ctx context.Context, limit, offset int) ([]entity.ReconciliationRun, int, error)
	GetRun(ctx context.Context, id uuidv7.UUID) (*entity.ReconciliationRun, error)
}

type RateLimitRepository interface {
	Increment(ctx context.Context, bucketKey string, windowStart time.Time, amountMinor int64) (count int, amount int64, err error)
}

type SuspiciousEventRepository interface {
	Create(ctx context.Context, ev *entity.SuspiciousEvent) error
	List(ctx context.Context, limit, offset int) ([]entity.SuspiciousEvent, int, error)
}
