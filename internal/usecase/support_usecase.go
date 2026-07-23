package usecase

import (
	"context"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/repository/postgres"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/domain/repository"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type SupportUseCase struct {
	users     repository.UserRepository
	wallets   repository.WalletRepository
	accounts  repository.LedgerAccountRepository
	ledger    repository.LedgerRepository
	recon     repository.ReconciliationRepository
	suspicious repository.SuspiciousEventRepository
	webhooks  *postgres.WebhookListRepository
	walletUC  *WalletUseCase
}

func NewSupportUseCase(
	users repository.UserRepository,
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
	recon repository.ReconciliationRepository,
	suspicious repository.SuspiciousEventRepository,
	webhooks *postgres.WebhookListRepository,
	walletUC *WalletUseCase,
) *SupportUseCase {
	return &SupportUseCase{
		users: users, wallets: wallets, accounts: accounts, ledger: ledger,
		recon: recon, suspicious: suspicious, webhooks: webhooks, walletUC: walletUC,
	}
}

func (uc *SupportUseCase) ListUsers(ctx context.Context, page, pageSize int) ([]entity.User, int, error) {
	return uc.users.List(ctx, pageSize, (page-1)*pageSize)
}

func (uc *SupportUseCase) GetUser(ctx context.Context, id uuidv7.UUID) (*entity.User, error) {
	return uc.users.GetByID(ctx, id)
}

func (uc *SupportUseCase) ListUserWallets(ctx context.Context, userID uuidv7.UUID) ([]WalletView, error) {
	return uc.walletUC.List(ctx, userID)
}

func (uc *SupportUseCase) GetWallet(ctx context.Context, walletID uuidv7.UUID) (*WalletView, error) {
	return uc.walletUC.Get(ctx, uuidv7.Nil, walletID, true)
}

func (uc *SupportUseCase) ListWalletTransactions(ctx context.Context, walletID uuidv7.UUID, page, pageSize int) ([]entity.LedgerEntry, int, error) {
	return uc.walletUC.ListTransactions(ctx, uuidv7.Nil, walletID, page, pageSize, true)
}

func (uc *SupportUseCase) GetTransaction(ctx context.Context, id uuidv7.UUID) (*entity.LedgerTransaction, error) {
	return uc.ledger.GetTransaction(ctx, id)
}

func (uc *SupportUseCase) ListWebhooks(ctx context.Context, eventID string, page, pageSize int) ([]postgres.WebhookEventView, int, error) {
	return uc.webhooks.List(ctx, eventID, pageSize, (page-1)*pageSize)
}

func (uc *SupportUseCase) ListSuspicious(ctx context.Context, page, pageSize int) ([]entity.SuspiciousEvent, int, error) {
	return uc.suspicious.List(ctx, pageSize, (page-1)*pageSize)
}

func (uc *SupportUseCase) ListReconRuns(ctx context.Context, page, pageSize int) ([]entity.ReconciliationRun, int, error) {
	return uc.recon.ListRuns(ctx, pageSize, (page-1)*pageSize)
}

type StatementUseCase struct {
	wallets  repository.WalletRepository
	accounts repository.LedgerAccountRepository
	ledger   repository.LedgerRepository
}

func NewStatementUseCase(
	wallets repository.WalletRepository,
	accounts repository.LedgerAccountRepository,
	ledger repository.LedgerRepository,
) *StatementUseCase {
	return &StatementUseCase{wallets: wallets, accounts: accounts, ledger: ledger}
}

type StatementData struct {
	Wallet         *entity.Wallet
	From           time.Time
	To             time.Time
	OpeningBalance int64
	ClosingBalance int64
	Entries        []entity.LedgerEntry
}

func (uc *StatementUseCase) Build(ctx context.Context, ownerID, walletID uuidv7.UUID, from, to time.Time, allowAny bool) (*StatementData, error) {
	wallet, err := uc.wallets.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	if !allowAny && wallet.OwnerUserID != ownerID {
		return nil, entity.ErrForbidden
	}
	account, err := uc.accounts.GetByWalletID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	opening, err := uc.ledger.BalanceForAccountBefore(ctx, account.ID, from)
	if err != nil {
		return nil, err
	}
	entries, err := uc.ledger.ListEntriesForWalletInRange(ctx, walletID, from, to)
	if err != nil {
		return nil, err
	}
	closing := opening
	for _, e := range entries {
		if e.Direction == entity.DirectionCredit {
			closing += e.AmountMinor
		} else {
			closing -= e.AmountMinor
		}
	}
	return &StatementData{
		Wallet: wallet, From: from, To: to,
		OpeningBalance: opening, ClosingBalance: closing, Entries: entries,
	}, nil
}
