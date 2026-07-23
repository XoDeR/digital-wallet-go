package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type AdminUseCase struct {
	wallets  repository.WalletRepository
	accounts repository.LedgerAccountRepository
	ledger   repository.LedgerRepository
	recon    repository.ReconciliationRepository
	tx       database.TransactionManager
}

func NewAdminUseCase(
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
	recon repository.ReconciliationRepository,
	tx database.TransactionManager,
) *AdminUseCase {
	return &AdminUseCase{wallets: wallets, accounts: accounts, ledger: ledger, recon: recon, tx: tx}
}

func (uc *AdminUseCase) Refund(ctx context.Context, adminID, txnID uuidv7.UUID, reason string) (*entity.LedgerTransaction, error) {
	var out *entity.LedgerTransaction
	err := uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		orig, err := uc.ledger.GetTransaction(ctx, txnID)
		if err != nil {
			return err
		}
		if orig.TxnType == entity.TxnTypeRefund {
			return fmt.Errorf("cannot refund a refund")
		}
		now := time.Now().UTC()
		newID := uuidv7.New()
		entries := make([]entity.LedgerEntry, 0, len(orig.Entries))
		for _, e := range orig.Entries {
			dir := entity.DirectionCredit
			if e.Direction == entity.DirectionCredit {
				dir = entity.DirectionDebit
			}
			entries = append(entries, entity.LedgerEntry{
				ID: uuidv7.New(), TransactionID: newID, AccountID: e.AccountID,
				Direction: dir, AmountMinor: e.AmountMinor, Currency: e.Currency, CreatedAt: now,
			})
		}
		if err := entity.ValidateBalanced(entries); err != nil {
			return err
		}
		rev := txnID
		txn := &entity.LedgerTransaction{
			ID: newID, TxnType: entity.TxnTypeRefund,
			Reference: orig.Reference, Description: reason,
			ReversesTransactionID: &rev,
			FxRate: orig.FxRate, SrcCurrency: orig.SrcCurrency, DstCurrency: orig.DstCurrency,
			SrcAmountMinor: orig.SrcAmountMinor, DstAmountMinor: orig.DstAmountMinor,
			CreatedBy: &adminID, CreatedAt: now, Entries: entries,
		}
		if err := uc.ledger.CreateTransaction(ctx, txn); err != nil {
			return err
		}
		out = txn
		return nil
	})
	return out, err
}

func (uc *AdminUseCase) FreezeWallet(ctx context.Context, walletID uuidv7.UUID, freeze bool) error {
	status := entity.WalletStatusActive
	if freeze {
		status = entity.WalletStatusFrozen
	}
	return uc.wallets.UpdateStatus(ctx, walletID, status)
}

func (uc *AdminUseCase) RunReconciliation(ctx context.Context) (*entity.ReconciliationRun, error) {
	started := time.Now().UTC()
	totals, err := uc.recon.CurrencyTotals(ctx)
	if err != nil {
		return nil, err
	}
	unbalanced, err := uc.recon.UnbalancedTransactionCount(ctx)
	if err != nil {
		return nil, err
	}
	var debit, credit, imbalance int64
	type detail struct {
		Currency    string `json:"currency"`
		DebitTotal  int64  `json:"debit_total"`
		CreditTotal int64  `json:"credit_total"`
		Imbalance   int64  `json:"imbalance"`
	}
	details := make([]detail, 0, len(totals))
	for _, t := range totals {
		imb := t.DebitTotal - t.CreditTotal
		if imb < 0 {
			imb = -imb
		}
		debit += t.DebitTotal
		credit += t.CreditTotal
		imbalance += imb
		details = append(details, detail{
			Currency: t.Currency, DebitTotal: t.DebitTotal, CreditTotal: t.CreditTotal, Imbalance: imb,
		})
	}
	status := entity.ReconStatusOK
	notes := "ledger balanced per currency"
	if imbalance != 0 || unbalanced > 0 {
		status = entity.ReconStatusImbalance
		notes = fmt.Sprintf("imbalance detected; unbalanced_txn_groups=%d", unbalanced)
	}
	raw, _ := json.Marshal(map[string]any{
		"per_currency":             details,
		"unbalanced_txn_groups":    unbalanced,
	})
	run := &entity.ReconciliationRun{
		ID: uuidv7.New(), Status: status,
		DebitTotal: debit, CreditTotal: credit, Imbalance: imbalance,
		Details: raw, Notes: notes, StartedAt: started, FinishedAt: time.Now().UTC(),
	}
	if err := uc.recon.SaveRun(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

func (uc *AdminUseCase) ListReconRuns(ctx context.Context, page, pageSize int) ([]entity.ReconciliationRun, int, error) {
	offset := (page - 1) * pageSize
	return uc.recon.ListRuns(ctx, pageSize, offset)
}
