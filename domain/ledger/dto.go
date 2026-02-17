package ledger

import (
	"time"

	"github.com/akeren/go-api-foundry/internal/models"
)

// NOTE: Money is represented as int64 minor units (e.g. cents). No floats.
// I'm aware of the decimal package, but I prefer using integers for simplicity and performance.

type CreateAccountRequest struct {
	Name string `json:"name" binding:"required" validate:"required"`
}

type CreateAccountResponse struct {
	AccountID string    `json:"account_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type DepositRequest struct {
	AccountID string `json:"account_id" binding:"required" validate:"required"`
	Amount    int64  `json:"amount" binding:"required" validate:"required,gt=0"`
	Currency  string `json:"currency" binding:"omitempty" validate:"omitempty,oneof=USD NGN EUR GBP"`
}

type WithdrawRequest struct {
	AccountID string `json:"account_id" binding:"required" validate:"required"`
	Amount    int64  `json:"amount" binding:"required" validate:"required,gt=0"`
	Currency  string `json:"currency" binding:"omitempty" validate:"omitempty,oneof=USD NGN EUR GBP"`
}

type TransferRequest struct {
	FromAccountID string `json:"from_account_id" binding:"required" validate:"required"`
	ToAccountID   string `json:"to_account_id" binding:"required" validate:"required"`
	Amount        int64  `json:"amount" binding:"required" validate:"required,gt=0"`
	Currency      string `json:"currency" binding:"omitempty" validate:"omitempty,oneof=USD NGN EUR GBP"`
}

type BalanceResponse struct {
	AccountID string `json:"account_id"`
	Balance   int64  `json:"balance"`
	Currency  string `json:"currency"`
}

type LedgerEntryDTO struct {
	AccountID      string           `json:"account_id"`
	TransactionID  string           `json:"transaction_id"`
	ClerkType      models.ClerkType `json:"clerk_type"`
	EntryType      models.EntryType `json:"direction"`
	AvailableDelta int64            `json:"available_delta"`
	PendingDelta   int64            `json:"pending_delta"`
	Currency       string           `json:"currency"`
}

type TransactionResponse struct {
	TransactionID   string           `json:"transaction_id"`
	EntryType       models.EntryType `json:"entry_type"`
	ClerkType       models.ClerkType `json:"clerk_type"`
	Amount          int64            `json:"amount"`
	Currency        string           `json:"currency"`
	IdempotencyKey  string           `json:"idempotency_key,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	RelatedAccounts []string         `json:"related_accounts"`
	Entries         []LedgerEntryDTO `json:"entries"`
}
