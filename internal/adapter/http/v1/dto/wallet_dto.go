package dto

type CreateWalletRequest struct {
	Currency string `json:"currency" binding:"required,len=3"`
}

type WalletResponse struct {
	ID          string `json:"id"`
	OwnerUserID string `json:"owner_user_id"`
	Currency    string `json:"currency"`
	Status      string `json:"status"`
	Balance     int64  `json:"balance_minor"`
	CreatedAt   string `json:"created_at"`
}

type LedgerEntryResponse struct {
	ID            string `json:"id"`
	TransactionID string `json:"transaction_id"`
	Direction     string `json:"direction"`
	AmountMinor   int64  `json:"amount_minor"`
	Currency      string `json:"currency"`
	CreatedAt     string `json:"created_at"`
}
