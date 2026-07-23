package dto

import "encoding/json"

type TransferRequest struct {
	FromWalletID string `json:"from_wallet_id" binding:"required"`
	ToWalletID   string `json:"to_wallet_id" binding:"required"`
	AmountMinor  int64  `json:"amount_minor" binding:"required,gt=0"`
	Description  string `json:"description"`
}

type PaymentWebhookRequest struct {
	EventID     string `json:"event_id" binding:"required"`
	Type        string `json:"type" binding:"required"`
	WalletID    string `json:"wallet_id" binding:"required"`
	AmountMinor int64  `json:"amount_minor" binding:"required,gt=0"`
	Currency    string `json:"currency" binding:"required,len=3"`
}

type TransactionResponse struct {
	ID             string   `json:"id"`
	Type           string   `json:"type"`
	Description    string   `json:"description,omitempty"`
	SrcCurrency    string   `json:"src_currency,omitempty"`
	DstCurrency    string   `json:"dst_currency,omitempty"`
	SrcAmountMinor int64    `json:"src_amount_minor,omitempty"`
	DstAmountMinor int64    `json:"dst_amount_minor,omitempty"`
	FxRate         *float64 `json:"fx_rate,omitempty"`
	CreatedAt      string   `json:"created_at"`
}

type UpsertFxRateRequest struct {
	FromCCY string  `json:"from_ccy" binding:"required,len=3"`
	ToCCY   string  `json:"to_ccy" binding:"required,len=3"`
	Rate    float64 `json:"rate" binding:"required,gt=0"`
}

type RefundRequest struct {
	TransactionID string `json:"transaction_id" binding:"required"`
	Reason        string `json:"reason" binding:"required"`
}

type ReconRunResponse struct {
	ID          string          `json:"id"`
	Status      string          `json:"status"`
	DebitTotal  int64           `json:"debit_total"`
	CreditTotal int64           `json:"credit_total"`
	Imbalance   int64           `json:"imbalance"`
	Notes       string          `json:"notes,omitempty"`
	Details     json.RawMessage `json:"details,omitempty"`
	StartedAt   string          `json:"started_at"`
	FinishedAt  string          `json:"finished_at"`
}

type WebhookEventResponse struct {
	ID          string          `json:"id"`
	EventID     string          `json:"event_id"`
	Payload     json.RawMessage `json:"payload"`
	ProcessedAt string          `json:"processed_at"`
}

type SuspiciousEventResponse struct {
	ID        string `json:"id"`
	ActorKey  string `json:"actor_key"`
	Action    string `json:"action"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"created_at"`
}
