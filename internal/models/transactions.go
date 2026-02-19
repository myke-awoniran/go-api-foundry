package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusPending   TransactionStatus = "pending"
)

type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeTransfer   TransactionType = "transfer"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

type Transaction struct {
	gorm.Model
	ID              uuid.UUID              `gorm:"type:uuid;primaryKey" json:"id"`
	IdempotencyKey  string                 `gorm:"type:varchar(255);uniqueIndex;not null" json:"idempotency_key"`
	TransactionType TransactionType        `gorm:"type:varchar(50);not null" json:"transaction_type"`
	Status          TransactionStatus      `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`
	Metadata        map[string]interface{} `gorm:"type:jsonb" json:"metadata,omitempty"`
	CompletedAt     *time.Time             `gorm:"type:timestamp" json:"completed_at,omitempty"`
	LedgerEntries   []LedgerEntry          `gorm:"foreignKey:TransactionID" json:"-"`
}

func (txn *Transaction) BeforeCreate(tx *gorm.DB) error {
	if txn.ID == uuid.Nil {
		txn.ID = uuid.New()
	}
	return nil
}
