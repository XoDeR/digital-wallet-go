package entity

import (
	"errors"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrWalletFrozen      = errors.New("wallet is frozen")
	ErrCurrencyMismatch  = errors.New("currency mismatch")
	ErrUnbalancedLedger  = errors.New("ledger entries are unbalanced")
	ErrInvalidAmount     = errors.New("amount must be positive")
)

type WalletStatus string

const (
	WalletStatusActive WalletStatus = "active"
	WalletStatusFrozen WalletStatus = "frozen"
)

type Wallet struct {
	ID          uuidv7.UUID
	OwnerUserID uuidv7.UUID
	Currency    string
	Status      WalletStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewWallet(ownerID uuidv7.UUID, currency string) (*Wallet, error) {
	if currency != "USD" && currency != "EUR" && currency != "GBP" {
		return nil, fmt.Errorf("%w: unsupported currency %s", ErrInvalidAmount, currency)
	}
	now := time.Now().UTC()
	return &Wallet{
		ID:          uuidv7.New(),
		OwnerUserID: ownerID,
		Currency:    currency,
		Status:      WalletStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (w *Wallet) IsActive() bool {
	return w.Status == WalletStatusActive
}

type AccountType string

const (
	AccountTypeAsset     AccountType = "asset"
	AccountTypeLiability AccountType = "liability"
	AccountTypeRevenue   AccountType = "revenue"
	AccountTypeExpense   AccountType = "expense"
)

type LedgerAccount struct {
	ID          uuidv7.UUID
	Code        string
	AccountType AccountType
	Currency    string
	WalletID    *uuidv7.UUID
	CreatedAt   time.Time
}

type TxnType string

const (
	TxnTypeDeposit    TxnType = "deposit"
	TxnTypeTransfer   TxnType = "transfer"
	TxnTypeFXTransfer TxnType = "fx_transfer"
	TxnTypeRefund     TxnType = "refund"
)

type Direction string

const (
	DirectionDebit  Direction = "debit"
	DirectionCredit Direction = "credit"
)

type LedgerTransaction struct {
	ID                     uuidv7.UUID
	TxnType                TxnType
	Reference              string
	Description            string
	ReversesTransactionID  *uuidv7.UUID
	FxRate                 *float64
	SrcCurrency            string
	DstCurrency            string
	SrcAmountMinor         int64
	DstAmountMinor         int64
	CreatedBy              *uuidv7.UUID
	CreatedAt              time.Time
	Entries                []LedgerEntry
}

type LedgerEntry struct {
	ID            uuidv7.UUID
	TransactionID uuidv7.UUID
	AccountID     uuidv7.UUID
	Direction     Direction
	AmountMinor   int64
	Currency      string
	CreatedAt     time.Time
}

// ValidateBalanced ensures debits == credits per currency.
func ValidateBalanced(entries []LedgerEntry) error {
	totals := map[string]int64{}
	for _, e := range entries {
		if e.AmountMinor <= 0 {
			return ErrInvalidAmount
		}
		switch e.Direction {
		case DirectionDebit:
			totals[e.Currency] += e.AmountMinor
		case DirectionCredit:
			totals[e.Currency] -= e.AmountMinor
		default:
			return ErrUnbalancedLedger
		}
	}
	for _, v := range totals {
		if v != 0 {
			return ErrUnbalancedLedger
		}
	}
	return nil
}

func NewPairEntries(txnID, debitAccount, creditAccount uuidv7.UUID, amount int64, currency string) ([]LedgerEntry, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	now := time.Now().UTC()
	entries := []LedgerEntry{
		{ID: uuidv7.New(), TransactionID: txnID, AccountID: debitAccount, Direction: DirectionDebit, AmountMinor: amount, Currency: currency, CreatedAt: now},
		{ID: uuidv7.New(), TransactionID: txnID, AccountID: creditAccount, Direction: DirectionCredit, AmountMinor: amount, Currency: currency, CreatedAt: now},
	}
	if err := ValidateBalanced(entries); err != nil {
		return nil, err
	}
	return entries, nil
}
