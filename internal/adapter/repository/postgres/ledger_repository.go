package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type WalletRepository struct {
	*BaseRepository
}

func NewWalletRepository(db *sqlx.DB) *WalletRepository {
	return &WalletRepository{BaseRepository: NewBaseRepository(db)}
}

type walletRow struct {
	ID          uuidv7.UUID `db:"id"`
	OwnerUserID uuidv7.UUID `db:"owner_user_id"`
	Currency    string      `db:"currency"`
	Status      string      `db:"status"`
	CreatedAt   time.Time   `db:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at"`
}

func mapWallet(r walletRow) entity.Wallet {
	return entity.Wallet{
		ID: r.ID, OwnerUserID: r.OwnerUserID, Currency: strings.TrimSpace(r.Currency),
		Status: entity.WalletStatus(r.Status), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func (r *WalletRepository) Create(ctx context.Context, wallet *entity.Wallet) error {
	return r.Exec(ctx, `
		INSERT INTO wallets (id, owner_user_id, currency, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, wallet.ID, wallet.OwnerUserID, wallet.Currency, wallet.Status, wallet.CreatedAt, wallet.UpdatedAt)
}

func (r *WalletRepository) GetByID(ctx context.Context, id uuidv7.UUID) (*entity.Wallet, error) {
	var row walletRow
	err := r.Get(ctx, &row, `SELECT id, owner_user_id, currency, status, created_at, updated_at FROM wallets WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	w := mapWallet(row)
	return &w, nil
}

func (r *WalletRepository) ListByOwner(ctx context.Context, ownerID uuidv7.UUID) ([]entity.Wallet, error) {
	var rows []walletRow
	if err := r.Select(ctx, &rows, `
		SELECT id, owner_user_id, currency, status, created_at, updated_at
		FROM wallets WHERE owner_user_id = $1 ORDER BY created_at
	`, ownerID); err != nil {
		return nil, err
	}
	out := make([]entity.Wallet, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapWallet(row))
	}
	return out, nil
}

func (r *WalletRepository) LockByIDs(ctx context.Context, ids []uuidv7.UUID) ([]entity.Wallet, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	sorted := append([]uuidv7.UUID(nil), ids...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].String() < sorted[j].String() })
	strs := make([]string, len(sorted))
	for i, id := range sorted {
		strs[i] = id.String()
	}
	var rows []walletRow
	query := `
		SELECT id, owner_user_id, currency, status, created_at, updated_at
		FROM wallets WHERE id = ANY($1) ORDER BY id FOR UPDATE
	`
	if err := r.Select(ctx, &rows, query, pq.Array(strs)); err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, entity.ErrNotFound
	}
	out := make([]entity.Wallet, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapWallet(row))
	}
	return out, nil
}

func (r *WalletRepository) UpdateStatus(ctx context.Context, id uuidv7.UUID, status entity.WalletStatus) error {
	return r.Exec(ctx, `UPDATE wallets SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
}

type LedgerAccountRepository struct {
	*BaseRepository
}

func NewLedgerAccountRepository(db *sqlx.DB) *LedgerAccountRepository {
	return &LedgerAccountRepository{BaseRepository: NewBaseRepository(db)}
}

type accountRow struct {
	ID          uuidv7.UUID  `db:"id"`
	Code        string       `db:"code"`
	AccountType string       `db:"account_type"`
	Currency    string       `db:"currency"`
	WalletID    *uuidv7.UUID `db:"wallet_id"`
	CreatedAt   time.Time    `db:"created_at"`
}

func mapAccount(r accountRow) entity.LedgerAccount {
	return entity.LedgerAccount{
		ID: r.ID, Code: r.Code, AccountType: entity.AccountType(r.AccountType),
		Currency: strings.TrimSpace(r.Currency), WalletID: r.WalletID, CreatedAt: r.CreatedAt,
	}
}

func (r *LedgerAccountRepository) Create(ctx context.Context, account *entity.LedgerAccount) error {
	return r.Exec(ctx, `
		INSERT INTO ledger_accounts (id, code, account_type, currency, wallet_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, account.ID, account.Code, account.AccountType, account.Currency, account.WalletID, account.CreatedAt)
}

func (r *LedgerAccountRepository) GetByCode(ctx context.Context, code string) (*entity.LedgerAccount, error) {
	var row accountRow
	err := r.Get(ctx, &row, `
		SELECT id, code, account_type, currency, wallet_id, created_at FROM ledger_accounts WHERE code = $1
	`, code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a := mapAccount(row)
	return &a, nil
}

func (r *LedgerAccountRepository) GetByWalletID(ctx context.Context, walletID uuidv7.UUID) (*entity.LedgerAccount, error) {
	var row accountRow
	err := r.Get(ctx, &row, `
		SELECT id, code, account_type, currency, wallet_id, created_at
		FROM ledger_accounts WHERE wallet_id = $1
	`, walletID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a := mapAccount(row)
	return &a, nil
}

type LedgerRepository struct {
	*BaseRepository
}

func NewLedgerRepository(db *sqlx.DB) *LedgerRepository {
	return &LedgerRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *LedgerRepository) CreateTransaction(ctx context.Context, txn *entity.LedgerTransaction) error {
	if err := entity.ValidateBalanced(txn.Entries); err != nil {
		return err
	}
	err := r.Exec(ctx, `
		INSERT INTO ledger_transactions (
			id, txn_type, reference, description, reverses_transaction_id,
			fx_rate, src_currency, dst_currency, src_amount_minor, dst_amount_minor,
			created_by, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, txn.ID, txn.TxnType, nullStr(txn.Reference), nullStr(txn.Description), txn.ReversesTransactionID,
		txn.FxRate, nullStr(txn.SrcCurrency), nullStr(txn.DstCurrency),
		nullInt64(txn.SrcAmountMinor), nullInt64(txn.DstAmountMinor),
		txn.CreatedBy, txn.CreatedAt)
	if err != nil {
		return err
	}
	for _, e := range txn.Entries {
		if err := r.Exec(ctx, `
			INSERT INTO ledger_entries (id, transaction_id, account_id, direction, amount_minor, currency, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, e.ID, e.TransactionID, e.AccountID, e.Direction, e.AmountMinor, e.Currency, e.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

func (r *LedgerRepository) GetTransaction(ctx context.Context, id uuidv7.UUID) (*entity.LedgerTransaction, error) {
	type txnRow struct {
		ID                    uuidv7.UUID  `db:"id"`
		TxnType               string       `db:"txn_type"`
		Reference             *string      `db:"reference"`
		Description           *string      `db:"description"`
		ReversesTransactionID *uuidv7.UUID `db:"reverses_transaction_id"`
		FxRate                *float64     `db:"fx_rate"`
		SrcCurrency           *string      `db:"src_currency"`
		DstCurrency           *string      `db:"dst_currency"`
		SrcAmountMinor        *int64       `db:"src_amount_minor"`
		DstAmountMinor        *int64       `db:"dst_amount_minor"`
		CreatedBy             *uuidv7.UUID `db:"created_by"`
		CreatedAt             time.Time    `db:"created_at"`
	}
	var row txnRow
	err := r.Get(ctx, &row, `
		SELECT id, txn_type, reference, description, reverses_transaction_id,
		       fx_rate, src_currency, dst_currency, src_amount_minor, dst_amount_minor,
		       created_by, created_at
		FROM ledger_transactions WHERE id = $1
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	type entryRow struct {
		ID            uuidv7.UUID `db:"id"`
		TransactionID uuidv7.UUID `db:"transaction_id"`
		AccountID     uuidv7.UUID `db:"account_id"`
		Direction     string      `db:"direction"`
		AmountMinor   int64       `db:"amount_minor"`
		Currency      string      `db:"currency"`
		CreatedAt     time.Time   `db:"created_at"`
	}
	var entryRows []entryRow
	if err := r.Select(ctx, &entryRows, `
		SELECT id, transaction_id, account_id, direction, amount_minor, currency, created_at
		FROM ledger_entries WHERE transaction_id = $1 ORDER BY created_at
	`, id); err != nil {
		return nil, err
	}
	txn := &entity.LedgerTransaction{
		ID: row.ID, TxnType: entity.TxnType(row.TxnType),
		ReversesTransactionID: row.ReversesTransactionID, FxRate: row.FxRate,
		CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
	}
	if row.Reference != nil {
		txn.Reference = *row.Reference
	}
	if row.Description != nil {
		txn.Description = *row.Description
	}
	if row.SrcCurrency != nil {
		txn.SrcCurrency = strings.TrimSpace(*row.SrcCurrency)
	}
	if row.DstCurrency != nil {
		txn.DstCurrency = strings.TrimSpace(*row.DstCurrency)
	}
	if row.SrcAmountMinor != nil {
		txn.SrcAmountMinor = *row.SrcAmountMinor
	}
	if row.DstAmountMinor != nil {
		txn.DstAmountMinor = *row.DstAmountMinor
	}
	for _, e := range entryRows {
		txn.Entries = append(txn.Entries, entity.LedgerEntry{
			ID: e.ID, TransactionID: e.TransactionID, AccountID: e.AccountID,
			Direction: entity.Direction(e.Direction), AmountMinor: e.AmountMinor,
			Currency: strings.TrimSpace(e.Currency), CreatedAt: e.CreatedAt,
		})
	}
	return txn, nil
}

func (r *LedgerRepository) ListEntriesForWallet(ctx context.Context, walletID uuidv7.UUID, limit, offset int) ([]entity.LedgerEntry, int, error) {
	var total int
	if err := r.Get(ctx, &total, `
		SELECT COUNT(*) FROM ledger_entries e
		JOIN ledger_accounts a ON a.id = e.account_id
		WHERE a.wallet_id = $1
	`, walletID); err != nil {
		return nil, 0, err
	}
	type entryRow struct {
		ID            uuidv7.UUID `db:"id"`
		TransactionID uuidv7.UUID `db:"transaction_id"`
		AccountID     uuidv7.UUID `db:"account_id"`
		Direction     string      `db:"direction"`
		AmountMinor   int64       `db:"amount_minor"`
		Currency      string      `db:"currency"`
		CreatedAt     time.Time   `db:"created_at"`
	}
	var rows []entryRow
	if err := r.Select(ctx, &rows, `
		SELECT e.id, e.transaction_id, e.account_id, e.direction, e.amount_minor, e.currency, e.created_at
		FROM ledger_entries e
		JOIN ledger_accounts a ON a.id = e.account_id
		WHERE a.wallet_id = $1
		ORDER BY e.created_at DESC
		LIMIT $2 OFFSET $3
	`, walletID, limit, offset); err != nil {
		return nil, 0, err
	}
	out := make([]entity.LedgerEntry, 0, len(rows))
	for _, e := range rows {
		out = append(out, entity.LedgerEntry{
			ID: e.ID, TransactionID: e.TransactionID, AccountID: e.AccountID,
			Direction: entity.Direction(e.Direction), AmountMinor: e.AmountMinor,
			Currency: strings.TrimSpace(e.Currency), CreatedAt: e.CreatedAt,
		})
	}
	return out, total, nil
}

func (r *LedgerRepository) BalanceForAccount(ctx context.Context, accountID uuidv7.UUID) (int64, error) {
	// Liability wallets: credit increases balance, debit decreases.
	var balance int64
	err := r.Get(ctx, &balance, `
		SELECT COALESCE(SUM(
			CASE WHEN direction = 'credit' THEN amount_minor
			     WHEN direction = 'debit' THEN -amount_minor
			     ELSE 0 END
		), 0)
		FROM ledger_entries WHERE account_id = $1
	`, accountID)
	if err != nil {
		return 0, fmt.Errorf("balance: %w", err)
	}
	return balance, nil
}

func (r *LedgerRepository) BalanceForAccountBefore(ctx context.Context, accountID uuidv7.UUID, before time.Time) (int64, error) {
	var balance int64
	err := r.Get(ctx, &balance, `
		SELECT COALESCE(SUM(
			CASE WHEN direction = 'credit' THEN amount_minor
			     WHEN direction = 'debit' THEN -amount_minor
			     ELSE 0 END
		), 0)
		FROM ledger_entries WHERE account_id = $1 AND created_at < $2
	`, accountID, before)
	if err != nil {
		return 0, fmt.Errorf("balance before: %w", err)
	}
	return balance, nil
}

func (r *LedgerRepository) ListEntriesForWalletInRange(ctx context.Context, walletID uuidv7.UUID, from, to time.Time) ([]entity.LedgerEntry, error) {
	type entryRow struct {
		ID            uuidv7.UUID `db:"id"`
		TransactionID uuidv7.UUID `db:"transaction_id"`
		AccountID     uuidv7.UUID `db:"account_id"`
		Direction     string      `db:"direction"`
		AmountMinor   int64       `db:"amount_minor"`
		Currency      string      `db:"currency"`
		CreatedAt     time.Time   `db:"created_at"`
	}
	var rows []entryRow
	if err := r.Select(ctx, &rows, `
		SELECT e.id, e.transaction_id, e.account_id, e.direction, e.amount_minor, e.currency, e.created_at
		FROM ledger_entries e
		JOIN ledger_accounts a ON a.id = e.account_id
		WHERE a.wallet_id = $1 AND e.created_at >= $2 AND e.created_at < $3
		ORDER BY e.created_at ASC
	`, walletID, from, to); err != nil {
		return nil, err
	}
	out := make([]entity.LedgerEntry, 0, len(rows))
	for _, e := range rows {
		out = append(out, entity.LedgerEntry{
			ID: e.ID, TransactionID: e.TransactionID, AccountID: e.AccountID,
			Direction: entity.Direction(e.Direction), AmountMinor: e.AmountMinor,
			Currency: strings.TrimSpace(e.Currency), CreatedAt: e.CreatedAt,
		})
	}
	return out, nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullInt64(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}
