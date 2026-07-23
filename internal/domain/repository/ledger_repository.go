package repository

import (
	"context"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type WalletRepository interface {
	Create(ctx context.Context, wallet *entity.Wallet) error
	GetByID(ctx context.Context, id uuidv7.UUID) (*entity.Wallet, error)
	ListByOwner(ctx context.Context, ownerID uuidv7.UUID) ([]entity.Wallet, error)
	LockByIDs(ctx context.Context, ids []uuidv7.UUID) ([]entity.Wallet, error)
	UpdateStatus(ctx context.Context, id uuidv7.UUID, status entity.WalletStatus) error
}

type LedgerAccountRepository interface {
	Create(ctx context.Context, account *entity.LedgerAccount) error
	GetByCode(ctx context.Context, code string) (*entity.LedgerAccount, error)
	GetByWalletID(ctx context.Context, walletID uuidv7.UUID) (*entity.LedgerAccount, error)
}

type LedgerRepository interface {
	CreateTransaction(ctx context.Context, txn *entity.LedgerTransaction) error
	GetTransaction(ctx context.Context, id uuidv7.UUID) (*entity.LedgerTransaction, error)
	ListEntriesForWallet(ctx context.Context, walletID uuidv7.UUID, limit, offset int) ([]entity.LedgerEntry, int, error)
	ListEntriesForWalletInRange(ctx context.Context, walletID uuidv7.UUID, from, to time.Time) ([]entity.LedgerEntry, error)
	BalanceForAccount(ctx context.Context, accountID uuidv7.UUID) (int64, error)
	BalanceForAccountBefore(ctx context.Context, accountID uuidv7.UUID, before time.Time) (int64, error)
}
