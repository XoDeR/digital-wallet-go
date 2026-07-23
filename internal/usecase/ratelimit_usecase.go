package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

var ErrRateLimited = errors.New("rate limit exceeded")

type RateLimitUseCase struct {
	buckets    repository.RateLimitRepository
	suspicious repository.SuspiciousEventRepository
}

func NewRateLimitUseCase(buckets repository.RateLimitRepository, suspicious repository.SuspiciousEventRepository) *RateLimitUseCase {
	return &RateLimitUseCase{buckets: buckets, suspicious: suspicious}
}

func truncateWindow(t time.Time, d time.Duration) time.Time {
	return t.UTC().Truncate(d)
}

func (uc *RateLimitUseCase) CheckLogin(ctx context.Context, email, ip string) error {
	key := fmt.Sprintf("login_fail:%s:%s", email, ip)
	count, _, err := uc.buckets.Increment(ctx, key, truncateWindow(time.Now(), 15*time.Minute), 0)
	if err != nil {
		return err
	}
	if count > 10 {
		_ = uc.flag(ctx, key, "login", "too many failed logins")
		return ErrRateLimited
	}
	return nil
}

func (uc *RateLimitUseCase) CheckTransfer(ctx context.Context, userID uuidv7.UUID, amountMinor int64) error {
	now := time.Now().UTC()
	minKey := fmt.Sprintf("xfer_min:%s", userID.String())
	hourKey := fmt.Sprintf("xfer_hour:%s", userID.String())
	minCount, _, err := uc.buckets.Increment(ctx, minKey, truncateWindow(now, time.Minute), amountMinor)
	if err != nil {
		return err
	}
	hourCount, hourAmount, err := uc.buckets.Increment(ctx, hourKey, truncateWindow(now, time.Hour), amountMinor)
	if err != nil {
		return err
	}
	if minCount > 5 || hourCount > 50 || hourAmount > 1_000_000_00 { // $1,000,000.00 velocity
		_ = uc.flag(ctx, userID.String(), "transfer", "transfer velocity exceeded")
		return ErrRateLimited
	}
	return nil
}

func (uc *RateLimitUseCase) CheckWebhookIP(ctx context.Context, ip string) error {
	key := fmt.Sprintf("webhook_ip:%s", ip)
	count, _, err := uc.buckets.Increment(ctx, key, truncateWindow(time.Now(), time.Minute), 0)
	if err != nil {
		return err
	}
	if count > 60 {
		return ErrRateLimited
	}
	return nil
}

func (uc *RateLimitUseCase) FlagIdempotencyConflict(ctx context.Context, userID, key string) {
	actor := userID
	if actor == "" {
		actor = "unknown"
	}
	_ = uc.flag(ctx, actor, "idempotency", "idempotency key conflict: "+key)
}

func (uc *RateLimitUseCase) flag(ctx context.Context, actor, action, reason string) error {
	meta, _ := json.Marshal(map[string]string{"reason": reason})
	return uc.suspicious.Create(ctx, &entity.SuspiciousEvent{
		ActorKey: actor, Action: action, Reason: reason, Metadata: meta,
	})
}
