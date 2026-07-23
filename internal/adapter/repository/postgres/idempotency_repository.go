package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/jmoiron/sqlx"
)

type IdempotencyRepository struct {
	*BaseRepository
}

func NewIdempotencyRepository(db *sqlx.DB) *IdempotencyRepository {
	return &IdempotencyRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *IdempotencyRepository) Find(ctx context.Context, scope, key string) (*repository.IdempotencyRecord, error) {
	type row struct {
		ID           uuidv7.UUID  `db:"id"`
		Scope        string       `db:"scope"`
		Key          string       `db:"key"`
		UserID       *uuidv7.UUID `db:"user_id"`
		RequestHash  string       `db:"request_hash"`
		ResponseCode int          `db:"response_code"`
		ResponseBody []byte       `db:"response_body"`
	}
	var rec row
	err := r.Get(ctx, &rec, `
		SELECT id, scope, key, user_id, request_hash, response_code, response_body
		FROM idempotency_keys WHERE scope = $1 AND key = $2
	`, scope, key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &repository.IdempotencyRecord{
		ID: rec.ID, Scope: rec.Scope, Key: rec.Key, UserID: rec.UserID,
		RequestHash: rec.RequestHash, ResponseCode: rec.ResponseCode, ResponseBody: rec.ResponseBody,
	}, nil
}

func (r *IdempotencyRepository) Save(ctx context.Context, rec *repository.IdempotencyRecord) error {
	if rec.ID == uuidv7.Nil {
		rec.ID = uuidv7.New()
	}
	return r.Exec(ctx, `
		INSERT INTO idempotency_keys (id, scope, key, user_id, request_hash, response_code, response_body, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, rec.ID, rec.Scope, rec.Key, rec.UserID, rec.RequestHash, rec.ResponseCode, rec.ResponseBody, time.Now().UTC())
}

type WebhookEventRepository struct {
	*BaseRepository
}

func NewWebhookEventRepository(db *sqlx.DB) *WebhookEventRepository {
	return &WebhookEventRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *WebhookEventRepository) Exists(ctx context.Context, eventID string) (bool, error) {
	var n int
	err := r.Get(ctx, &n, `SELECT COUNT(1) FROM webhook_events WHERE event_id = $1`, eventID)
	return n > 0, err
}

func (r *WebhookEventRepository) Save(ctx context.Context, id uuidv7.UUID, eventID string, payload []byte) error {
	return r.Exec(ctx, `
		INSERT INTO webhook_events (id, event_id, payload, processed_at)
		VALUES ($1, $2, $3, NOW())
	`, id, eventID, payload)
}
