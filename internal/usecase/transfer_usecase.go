package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/pkg/money"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type TransferUseCase struct {
	wallets  repository.WalletRepository
	accounts repository.LedgerAccountRepository
	ledger   repository.LedgerRepository
	fx       repository.FxRateRepository
	poster   *LedgerPoster
	tx       database.TransactionManager
}

func NewTransferUseCase(
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
	fx repository.FxRateRepository,
	tx database.TransactionManager,
) *TransferUseCase {
	return &TransferUseCase{
		wallets: wallets, accounts: accounts, ledger: ledger, fx: fx,
		poster: NewLedgerPoster(wallets, accounts, ledger), tx: tx,
	}
}

type TransferResult struct {
	Transaction *entity.LedgerTransaction
}

func (uc *TransferUseCase) Transfer(ctx context.Context, userID, fromID, toID uuidv7.UUID, amount int64, description string) (*TransferResult, error) {
	if amount <= 0 {
		return nil, entity.ErrInvalidAmount
	}
	if fromID == toID {
		return nil, fmt.Errorf("cannot transfer to the same wallet")
	}

	var result *TransferResult
	err := uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		locked, err := uc.wallets.LockByIDs(ctx, []uuidv7.UUID{fromID, toID})
		if err != nil {
			return err
		}
		var from, to *entity.Wallet
		for i := range locked {
			w := locked[i]
			if w.ID == fromID {
				from = &w
			}
			if w.ID == toID {
				to = &w
			}
		}
		if from == nil || to == nil {
			return entity.ErrNotFound
		}
		if from.OwnerUserID != userID {
			return entity.ErrForbidden
		}
		if !from.IsActive() || !to.IsActive() {
			return entity.ErrWalletFrozen
		}

		fromAccount, err := uc.accounts.GetByWalletID(ctx, from.ID)
		if err != nil {
			return err
		}
		toAccount, err := uc.accounts.GetByWalletID(ctx, to.ID)
		if err != nil {
			return err
		}
		bal, err := uc.ledger.BalanceForAccount(ctx, fromAccount.ID)
		if err != nil {
			return err
		}

		if from.Currency == to.Currency {
			if bal < amount {
				return entity.ErrInsufficientFunds
			}
			txnID := uuidv7.New()
			entries, err := entity.NewPairEntries(txnID, fromAccount.ID, toAccount.ID, amount, from.Currency)
			if err != nil {
				return err
			}
			txn := &entity.LedgerTransaction{
				ID: txnID, TxnType: entity.TxnTypeTransfer, Description: description,
				SrcCurrency: from.Currency, DstCurrency: to.Currency,
				SrcAmountMinor: amount, DstAmountMinor: amount,
				CreatedBy: &userID, CreatedAt: time.Now().UTC(), Entries: entries,
			}
			if err := uc.ledger.CreateTransaction(ctx, txn); err != nil {
				return err
			}
			result = &TransferResult{Transaction: txn}
			return nil
		}

		// Cross-currency via FX stub
		rate, err := uc.fx.GetRate(ctx, from.Currency, to.Currency)
		if err != nil {
			return err
		}
		dstAmount, err := money.Convert(amount, rate)
		if err != nil {
			return err
		}
		if bal < amount {
			return entity.ErrInsufficientFunds
		}
		fxClearing, err := uc.accounts.GetByCode(ctx, "clearing:fx")
		if err != nil {
			return err
		}
		txnID := uuidv7.New()
		now := time.Now().UTC()
		entries := []entity.LedgerEntry{
			{ID: uuidv7.New(), TransactionID: txnID, AccountID: fromAccount.ID, Direction: entity.DirectionDebit, AmountMinor: amount, Currency: from.Currency, CreatedAt: now},
			{ID: uuidv7.New(), TransactionID: txnID, AccountID: fxClearing.ID, Direction: entity.DirectionCredit, AmountMinor: amount, Currency: from.Currency, CreatedAt: now},
			{ID: uuidv7.New(), TransactionID: txnID, AccountID: fxClearing.ID, Direction: entity.DirectionDebit, AmountMinor: dstAmount, Currency: to.Currency, CreatedAt: now},
			{ID: uuidv7.New(), TransactionID: txnID, AccountID: toAccount.ID, Direction: entity.DirectionCredit, AmountMinor: dstAmount, Currency: to.Currency, CreatedAt: now},
		}
		if err := entity.ValidateBalanced(entries); err != nil {
			return err
		}
		txn := &entity.LedgerTransaction{
			ID: txnID, TxnType: entity.TxnTypeFXTransfer, Description: description,
			FxRate: &rate, SrcCurrency: from.Currency, DstCurrency: to.Currency,
			SrcAmountMinor: amount, DstAmountMinor: dstAmount,
			CreatedBy: &userID, CreatedAt: now, Entries: entries,
		}
		if err := uc.ledger.CreateTransaction(ctx, txn); err != nil {
			return err
		}
		result = &TransferResult{Transaction: txn}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type PaymentWebhookUseCase struct {
	webhooks repository.WebhookEventRepository
	poster   *LedgerPoster
	tx       database.TransactionManager
}

func NewPaymentWebhookUseCase(
	webhooks repository.WebhookEventRepository,
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
	tx database.TransactionManager,
) *PaymentWebhookUseCase {
	return &PaymentWebhookUseCase{
		webhooks: webhooks,
		poster:   NewLedgerPoster(wallets, accounts, ledger),
		tx:       tx,
	}
}

type PaymentWebhookInput struct {
	EventID     string
	Type        string
	WalletID    uuidv7.UUID
	AmountMinor int64
	Currency    string
	RawPayload  []byte
}

func (uc *PaymentWebhookUseCase) Handle(ctx context.Context, in PaymentWebhookInput) (*entity.LedgerTransaction, error) {
	if in.Type != "payment.settled" && in.Type != "deposit" {
		return nil, fmt.Errorf("unsupported event type %s", in.Type)
	}
	if in.AmountMinor <= 0 {
		return nil, entity.ErrInvalidAmount
	}

	var txn *entity.LedgerTransaction
	err := uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		exists, err := uc.webhooks.Exists(ctx, in.EventID)
		if err != nil {
			return err
		}
		if exists {
			return entity.ErrConflict
		}
		wallet, err := uc.poster.wallets.GetByID(ctx, in.WalletID)
		if err != nil {
			return err
		}
		if wallet.Currency != in.Currency {
			return entity.ErrCurrencyMismatch
		}
		txn, err = uc.poster.PostDeposit(ctx, in.WalletID, in.AmountMinor, in.EventID, "payment webhook deposit", nil)
		if err != nil {
			return err
		}
		return uc.webhooks.Save(ctx, uuidv7.New(), in.EventID, in.RawPayload)
	})
	if err != nil {
		return nil, err
	}
	return txn, nil
}

var ErrIdempotencyConflict = errors.New("idempotency key reused with different request body")
