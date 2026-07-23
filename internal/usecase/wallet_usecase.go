package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type WalletUseCase struct {
	wallets  repository.WalletRepository
	accounts repository.LedgerAccountRepository
	ledger   repository.LedgerRepository
	tx       database.TransactionManager
}

func NewWalletUseCase(
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
	tx database.TransactionManager,
) *WalletUseCase {
	return &WalletUseCase{wallets: wallets, accounts: accounts, ledger: ledger, tx: tx}
}

type WalletView struct {
	Wallet  *entity.Wallet
	Balance int64
}

func (uc *WalletUseCase) Create(ctx context.Context, ownerID uuidv7.UUID, currency string) (*WalletView, error) {
	wallet, err := entity.NewWallet(ownerID, currency)
	if err != nil {
		return nil, err
	}
	err = uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		if err := uc.wallets.Create(ctx, wallet); err != nil {
			return err
		}
		wid := wallet.ID
		account := &entity.LedgerAccount{
			ID:          uuidv7.New(),
			Code:        fmt.Sprintf("wallet:%s", wallet.ID.String()),
			AccountType: entity.AccountTypeLiability,
			Currency:    wallet.Currency,
			WalletID:    &wid,
			CreatedAt:   time.Now().UTC(),
		}
		return uc.accounts.Create(ctx, account)
	})
	if err != nil {
		return nil, err
	}
	return &WalletView{Wallet: wallet, Balance: 0}, nil
}

func (uc *WalletUseCase) List(ctx context.Context, ownerID uuidv7.UUID) ([]WalletView, error) {
	wallets, err := uc.wallets.ListByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	views := make([]WalletView, 0, len(wallets))
	for i := range wallets {
		w := wallets[i]
		bal, err := uc.balance(ctx, w.ID)
		if err != nil {
			return nil, err
		}
		views = append(views, WalletView{Wallet: &w, Balance: bal})
	}
	return views, nil
}

func (uc *WalletUseCase) Get(ctx context.Context, ownerID, walletID uuidv7.UUID, allowAnyOwner bool) (*WalletView, error) {
	wallet, err := uc.wallets.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	if !allowAnyOwner && wallet.OwnerUserID != ownerID {
		return nil, entity.ErrForbidden
	}
	bal, err := uc.balance(ctx, wallet.ID)
	if err != nil {
		return nil, err
	}
	return &WalletView{Wallet: wallet, Balance: bal}, nil
}

func (uc *WalletUseCase) ListTransactions(ctx context.Context, ownerID, walletID uuidv7.UUID, page, pageSize int, allowAnyOwner bool) ([]entity.LedgerEntry, int, error) {
	wallet, err := uc.wallets.GetByID(ctx, walletID)
	if err != nil {
		return nil, 0, err
	}
	if !allowAnyOwner && wallet.OwnerUserID != ownerID {
		return nil, 0, entity.ErrForbidden
	}
	offset := (page - 1) * pageSize
	return uc.ledger.ListEntriesForWallet(ctx, walletID, pageSize, offset)
}

func (uc *WalletUseCase) balance(ctx context.Context, walletID uuidv7.UUID) (int64, error) {
	account, err := uc.accounts.GetByWalletID(ctx, walletID)
	if err != nil {
		return 0, err
	}
	return uc.ledger.BalanceForAccount(ctx, account.ID)
}

// LedgerPoster is the shared posting primitive used by transfers, deposits, refunds.
type LedgerPoster struct {
	wallets  repository.WalletRepository
	accounts repository.LedgerAccountRepository
	ledger   repository.LedgerRepository
}

func NewLedgerPoster(
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
) *LedgerPoster {
	return &LedgerPoster{wallets: wallets, accounts: accounts, ledger: ledger}
}

func (p *LedgerPoster) ClearingCode(currency string) string {
	return fmt.Sprintf("clearing:payments:%s", currency)
}

func (p *LedgerPoster) PostDeposit(ctx context.Context, walletID uuidv7.UUID, amount int64, reference, description string, createdBy *uuidv7.UUID) (*entity.LedgerTransaction, error) {
	wallet, err := p.wallets.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	if !wallet.IsActive() {
		return nil, entity.ErrWalletFrozen
	}
	walletAccount, err := p.accounts.GetByWalletID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	clearing, err := p.accounts.GetByCode(ctx, p.ClearingCode(wallet.Currency))
	if err != nil {
		return nil, err
	}
	txnID := uuidv7.New()
	entries, err := entity.NewPairEntries(txnID, clearing.ID, walletAccount.ID, amount, wallet.Currency)
	if err != nil {
		return nil, err
	}
	txn := &entity.LedgerTransaction{
		ID:             txnID,
		TxnType:        entity.TxnTypeDeposit,
		Reference:      reference,
		Description:    description,
		SrcCurrency:    wallet.Currency,
		DstCurrency:    wallet.Currency,
		SrcAmountMinor: amount,
		DstAmountMinor: amount,
		CreatedBy:      createdBy,
		CreatedAt:      time.Now().UTC(),
		Entries:        entries,
	}
	if err := p.ledger.CreateTransaction(ctx, txn); err != nil {
		return nil, err
	}
	return txn, nil
}
