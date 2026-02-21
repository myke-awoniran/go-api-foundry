package ledger

import (
	"time"

	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountBalanceResponse struct {
	AccountID uuid.UUID `json:"account_id"`
	Balance   string    `json:"balance"`
}

type DepositRequest struct {
	AccountID      uuid.UUID `json:"account_id" binding:"required"`
	Amount         float64   `json:"amount" binding:"required,min=1"`
	IdempotencyKey string    `json:"idempotency_key" binding:"required"`
}

type DepositResponse struct {
	AccountID       uuid.UUID                `json:"account_id"`
	Amount          decimal.Decimal          `json:"amount"`
	CompletedAt     *time.Time               `json:"completed_at,omitempty"`
	TransactionID   uuid.UUID                `json:"id"`
	TransactionType models.TransactionType   `json:"transaction_type"`
	Status          models.TransactionStatus `json:"status"`
}

type TransactionHistoryRequest struct {
	AccountID uuid.UUID
	Limit     int
	Offset    int
}

type TransactionHistoryResponse struct {
	Transaction  *models.Transaction  `json:"transaction"`
	Entries      []models.LedgerEntry `json:"entries"`
	Transactions []models.Transaction `json:"transactions"`
}

type TransferRequest struct {
	Amount         float64   `json:"amount"`
	FromAccountID  uuid.UUID `json:"from_account_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	ToAccountID    uuid.UUID `json:"to_account_id"`
}

type TransferResponse struct {
	Amount        string    `json:"amount"`
	FromAccountID uuid.UUID `json:"from_account_uid"`
	ToAccountID   uuid.UUID `json:"to_account_id"`
	TransactionID uuid.UUID `json:"transaction_id"`
}

type WithdrawalRequest struct {
	AccountID      uuid.UUID `json:"account_id"`
	Amount         float64   `json:"amount"`
	IdempotencyKey string    `json:"idempotency_key"`
}

type WithdrawalResponse struct {
	AccountID   uuid.UUID
	Amount      string
	CompletedAt time.Time
	Status      models.TransactionStatus
}
