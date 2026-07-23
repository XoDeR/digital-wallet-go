package usecase

import (
	"context"
	"strings"

	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
)

type FxUseCase struct {
	fx repository.FxRateRepository
}

func NewFxUseCase(fx repository.FxRateRepository) *FxUseCase {
	return &FxUseCase{fx: fx}
}

func (uc *FxUseCase) List(ctx context.Context) ([]repository.FxRate, error) {
	return uc.fx.List(ctx)
}

func (uc *FxUseCase) Upsert(ctx context.Context, from, to string, rate float64) error {
	return uc.fx.Upsert(ctx, strings.ToUpper(from), strings.ToUpper(to), rate)
}
