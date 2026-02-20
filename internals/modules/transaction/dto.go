package transaction

import "github.com/google/uuid"

type DepositRequest struct {
	AccountID      uuid.UUID `json:"account_id" binding:"required"`
	Amount         float64   `json:"amount" binding:"required,gt=0"`
	Narration      string    `json:"narration"`
	IdempotencyKey string    `json:"idempotency_key" binding:"required"`
}

type WithdrawRequest struct {
	AccountID      uuid.UUID `json:"account_id" binding:"required"`
	Amount         float64   `json:"amount" binding:"required,gt=0"`
	Narration      string    `json:"narration"`
	IdempotencyKey string    `json:"idempotency_key" binding:"required"`
}

type TransferRequest struct {
	AccountID              uuid.UUID `json:"account_id" binding:"required"`
	Amount                 float64   `json:"amount" binding:"required,gt=0"`
	RecipientName          string    `json:"recipient_name" binding:"required"`
	RecipientAccountNumber string    `json:"recipient_account_number" binding:"required"`
	RecipientBank          string    `json:"recipient_bank" binding:"required"`
	Narration              string    `json:"narration"`
	IdempotencyKey         string    `json:"idempotency_key" binding:"required"`
}

type TransactionResponse struct {
	ID              uuid.UUID         `json:"id"`
	Type            TransactionType   `json:"type"`
	Amount          float64           `json:"amount"`
	BalanceBefore   float64           `json:"balance_before"`
	BalanceAfter    float64           `json:"balance_after"`
	Status          TransactionStatus `json:"status"`
	Reference       string            `json:"reference"`
	Narration       string            `json:"narration,omitempty"`
	RecipientName   string            `json:"recipient_name,omitempty"`
	RecipientAccount string           `json:"recipient_account,omitempty"`
	RecipientBank   string            `json:"recipient_bank,omitempty"`
	CreatedAt       string            `json:"created_at"`
}

type TransactionHistoryResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Total        int64                 `json:"total"`
}
