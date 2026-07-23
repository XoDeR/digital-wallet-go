package repository

import (
	"context"

	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type IdempotencyRecord struct {
	ID           uuidv7.UUID
	Scope        string
	Key          string
	UserID       *uuidv7.UUID
	RequestHash  string
	ResponseCode int
	ResponseBody []byte
}

type IdempotencyRepository interface {
	Find(ctx context.Context, scope, key string) (*IdempotencyRecord, error)
	Save(ctx context.Context, rec *IdempotencyRecord) error
}

type WebhookEventRepository interface {
	Exists(ctx context.Context, eventID string) (bool, error)
	Save(ctx context.Context, id uuidv7.UUID, eventID string, payload []byte) error
}
