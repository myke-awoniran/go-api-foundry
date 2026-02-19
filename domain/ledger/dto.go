package ledger

import (
	"time"

	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/google/uuid"
)

type DepositRequest struct {
	AccountUUID    uuid.UUID `json:"account_uuid" binding:"required"`
	Amount         float64   `json:"amount" binding:"required,min=1"`
	IdempotencyKey string    `json:"idempotency_key" binding:"required"`
}

type DepositResponse struct {
	ID              uuid.UUID                `json:"id"`
	TransactionType models.TransactionType   `json:"transaction_type"`
	Status          models.TransactionStatus `json:"status"`
	Metadata        map[string]interface{}   `json:"metadata,omitempty"`
	CompletedAt     *time.Time               `json:"completed_at,omitempty"`
}

type TransactionHistoryResponse struct {
	Transaction *models.Transaction  `json:"transaction"`
	Entries     []models.LedgerEntry `json:"entries"`
}

type TransferRequest struct {
	FromAccountID  uuid.UUID `json:"from_account_id"`
	ToAccountID    uuid.UUID `json:"to_account_id"`
	Amount         float64   `json:"amount"`
	IdempotencyKey string    `json:"idempotency_key"`
}

type TransferResponse struct{}

type WithdrawalRequest struct {
	AccountID      uuid.UUID `json:"account_id"`
	Amount         float64   `json:"amount"`
	IdempotencyKey string    `json:"idempotency_key"`
}

type WithdrawalResponse struct{}
