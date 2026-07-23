package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/jmoiron/sqlx"
)

type ReconciliationRepository struct {
	*BaseRepository
}

func NewReconciliationRepository(db *sqlx.DB) *ReconciliationRepository {
	return &ReconciliationRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *ReconciliationRepository) CurrencyTotals(ctx context.Context) ([]repository.CurrencyTotal, error) {
	type row struct {
		Currency    string `db:"currency"`
		DebitTotal  int64  `db:"debit_total"`
		CreditTotal int64  `db:"credit_total"`
	}
	var rows []row
	if err := r.Select(ctx, &rows, `
		SELECT currency,
		       COALESCE(SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE 0 END), 0) AS debit_total,
		       COALESCE(SUM(CASE WHEN direction = 'credit' THEN amount_minor ELSE 0 END), 0) AS credit_total
		FROM ledger_entries
		GROUP BY currency
		ORDER BY currency
	`); err != nil {
		return nil, err
	}
	out := make([]repository.CurrencyTotal, 0, len(rows))
	for _, row := range rows {
		out = append(out, repository.CurrencyTotal{
			Currency: strings.TrimSpace(row.Currency), DebitTotal: row.DebitTotal, CreditTotal: row.CreditTotal,
		})
	}
	return out, nil
}

func (r *ReconciliationRepository) UnbalancedTransactionCount(ctx context.Context) (int, error) {
	var n int
	err := r.Get(ctx, &n, `
		SELECT COUNT(*) FROM (
			SELECT t.id
			FROM ledger_transactions t
			JOIN ledger_entries e ON e.transaction_id = t.id
			GROUP BY t.id, e.currency
			HAVING SUM(CASE WHEN e.direction = 'debit' THEN e.amount_minor ELSE 0 END)
			    <> SUM(CASE WHEN e.direction = 'credit' THEN e.amount_minor ELSE 0 END)
		) bad
	`)
	return n, err
}

func (r *ReconciliationRepository) SaveRun(ctx context.Context, run *entity.ReconciliationRun) error {
	if run.Details == nil {
		run.Details = []byte("{}")
	}
	return r.Exec(ctx, `
		INSERT INTO reconciliation_runs (id, status, debit_total, credit_total, imbalance, details, notes, started_at, finished_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, run.ID, run.Status, run.DebitTotal, run.CreditTotal, run.Imbalance, run.Details, nullStr(run.Notes), run.StartedAt, run.FinishedAt)
}

func (r *ReconciliationRepository) ListRuns(ctx context.Context, limit, offset int) ([]entity.ReconciliationRun, int, error) {
	var total int
	if err := r.Get(ctx, &total, `SELECT COUNT(*) FROM reconciliation_runs`); err != nil {
		return nil, 0, err
	}
	type row struct {
		ID          uuidv7.UUID     `db:"id"`
		Status      string          `db:"status"`
		DebitTotal  int64           `db:"debit_total"`
		CreditTotal int64           `db:"credit_total"`
		Imbalance   int64           `db:"imbalance"`
		Details     json.RawMessage `db:"details"`
		Notes       *string         `db:"notes"`
		StartedAt   time.Time       `db:"started_at"`
		FinishedAt  time.Time       `db:"finished_at"`
	}
	var rows []row
	if err := r.Select(ctx, &rows, `
		SELECT id, status, debit_total, credit_total, imbalance, details, notes, started_at, finished_at
		FROM reconciliation_runs ORDER BY started_at DESC LIMIT $1 OFFSET $2
	`, limit, offset); err != nil {
		return nil, 0, err
	}
	out := make([]entity.ReconciliationRun, 0, len(rows))
	for _, row := range rows {
		run := entity.ReconciliationRun{
			ID: row.ID, Status: entity.ReconStatus(row.Status),
			DebitTotal: row.DebitTotal, CreditTotal: row.CreditTotal, Imbalance: row.Imbalance,
			Details: row.Details, StartedAt: row.StartedAt, FinishedAt: row.FinishedAt,
		}
		if row.Notes != nil {
			run.Notes = *row.Notes
		}
		out = append(out, run)
	}
	return out, total, nil
}

func (r *ReconciliationRepository) GetRun(ctx context.Context, id uuidv7.UUID) (*entity.ReconciliationRun, error) {
	type row struct {
		ID          uuidv7.UUID     `db:"id"`
		Status      string          `db:"status"`
		DebitTotal  int64           `db:"debit_total"`
		CreditTotal int64           `db:"credit_total"`
		Imbalance   int64           `db:"imbalance"`
		Details     json.RawMessage `db:"details"`
		Notes       *string         `db:"notes"`
		StartedAt   time.Time       `db:"started_at"`
		FinishedAt  time.Time       `db:"finished_at"`
	}
	var rec row
	err := r.Get(ctx, &rec, `
		SELECT id, status, debit_total, credit_total, imbalance, details, notes, started_at, finished_at
		FROM reconciliation_runs WHERE id = $1
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	run := &entity.ReconciliationRun{
		ID: rec.ID, Status: entity.ReconStatus(rec.Status),
		DebitTotal: rec.DebitTotal, CreditTotal: rec.CreditTotal, Imbalance: rec.Imbalance,
		Details: rec.Details, StartedAt: rec.StartedAt, FinishedAt: rec.FinishedAt,
	}
	if rec.Notes != nil {
		run.Notes = *rec.Notes
	}
	return run, nil
}

type RateLimitRepository struct {
	*BaseRepository
}

func NewRateLimitRepository(db *sqlx.DB) *RateLimitRepository {
	return &RateLimitRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *RateLimitRepository) Increment(ctx context.Context, bucketKey string, windowStart time.Time, amountMinor int64) (int, int64, error) {
	if err := r.Exec(ctx, `
		INSERT INTO rate_limit_buckets (bucket_key, window_start, count, amount_minor)
		VALUES ($1, $2, 1, $3)
		ON CONFLICT (bucket_key, window_start)
		DO UPDATE SET count = rate_limit_buckets.count + 1,
		              amount_minor = rate_limit_buckets.amount_minor + EXCLUDED.amount_minor
	`, bucketKey, windowStart, amountMinor); err != nil {
		return 0, 0, err
	}
	type row struct {
		Count  int   `db:"count"`
		Amount int64 `db:"amount_minor"`
	}
	var rec row
	if err := r.Get(ctx, &rec, `
		SELECT count, amount_minor FROM rate_limit_buckets
		WHERE bucket_key = $1 AND window_start = $2
	`, bucketKey, windowStart); err != nil {
		return 0, 0, err
	}
	return rec.Count, rec.Amount, nil
}

type SuspiciousEventRepository struct {
	*BaseRepository
}

func NewSuspiciousEventRepository(db *sqlx.DB) *SuspiciousEventRepository {
	return &SuspiciousEventRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *SuspiciousEventRepository) Create(ctx context.Context, ev *entity.SuspiciousEvent) error {
	if ev.ID == uuidv7.Nil {
		ev.ID = uuidv7.New()
	}
	if ev.Metadata == nil {
		ev.Metadata = []byte("{}")
	}
	if ev.CreatedAt.IsZero() {
		ev.CreatedAt = time.Now().UTC()
	}
	return r.Exec(ctx, `
		INSERT INTO suspicious_events (id, actor_key, action, reason, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, ev.ID, ev.ActorKey, ev.Action, ev.Reason, ev.Metadata, ev.CreatedAt)
}

func (r *SuspiciousEventRepository) List(ctx context.Context, limit, offset int) ([]entity.SuspiciousEvent, int, error) {
	var total int
	if err := r.Get(ctx, &total, `SELECT COUNT(*) FROM suspicious_events`); err != nil {
		return nil, 0, err
	}
	type row struct {
		ID        uuidv7.UUID     `db:"id"`
		ActorKey  string          `db:"actor_key"`
		Action    string          `db:"action"`
		Reason    string          `db:"reason"`
		Metadata  json.RawMessage `db:"metadata"`
		CreatedAt time.Time       `db:"created_at"`
	}
	var rows []row
	if err := r.Select(ctx, &rows, `
		SELECT id, actor_key, action, reason, metadata, created_at
		FROM suspicious_events ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset); err != nil {
		return nil, 0, err
	}
	out := make([]entity.SuspiciousEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.SuspiciousEvent{
			ID: row.ID, ActorKey: row.ActorKey, Action: row.Action,
			Reason: row.Reason, Metadata: row.Metadata, CreatedAt: row.CreatedAt,
		})
	}
	return out, total, nil
}

type WebhookListRepository struct {
	*BaseRepository
}

func NewWebhookListRepository(db *sqlx.DB) *WebhookListRepository {
	return &WebhookListRepository{BaseRepository: NewBaseRepository(db)}
}

type WebhookEventView struct {
	ID          uuidv7.UUID
	EventID     string
	Payload     []byte
	ProcessedAt time.Time
}

func (r *WebhookListRepository) List(ctx context.Context, eventID string, limit, offset int) ([]WebhookEventView, int, error) {
	var total int
	var err error
	if eventID != "" {
		err = r.Get(ctx, &total, `SELECT COUNT(*) FROM webhook_events WHERE event_id = $1`, eventID)
	} else {
		err = r.Get(ctx, &total, `SELECT COUNT(*) FROM webhook_events`)
	}
	if err != nil {
		return nil, 0, err
	}
	type row struct {
		ID          uuidv7.UUID     `db:"id"`
		EventID     string          `db:"event_id"`
		Payload     json.RawMessage `db:"payload"`
		ProcessedAt time.Time       `db:"processed_at"`
	}
	var rows []row
	if eventID != "" {
		err = r.Select(ctx, &rows, `
			SELECT id, event_id, payload, processed_at FROM webhook_events
			WHERE event_id = $1 ORDER BY processed_at DESC LIMIT $2 OFFSET $3
		`, eventID, limit, offset)
	} else {
		err = r.Select(ctx, &rows, `
			SELECT id, event_id, payload, processed_at FROM webhook_events
			ORDER BY processed_at DESC LIMIT $1 OFFSET $2
		`, limit, offset)
	}
	if err != nil {
		return nil, 0, err
	}
	out := make([]WebhookEventView, 0, len(rows))
	for _, row := range rows {
		out = append(out, WebhookEventView{
			ID: row.ID, EventID: row.EventID, Payload: row.Payload, ProcessedAt: row.ProcessedAt,
		})
	}
	return out, total, nil
}
