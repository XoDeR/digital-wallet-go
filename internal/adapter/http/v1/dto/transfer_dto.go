package dto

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
