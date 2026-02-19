package models

import (
	"time"

	"github.com/google/uuid"
)

type LedgerEntryType string

const (
	LedgerEntryTypeCredit LedgerEntryType = "credit"
	LedgerEntryTypeDebit  LedgerEntryType = "debit"
)

type LedgerEntry struct {
	ID            int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TransactionID uuid.UUID       `gorm:"type:uuid;not null;index:idx_ledger_transaction" json:"transaction_id"`
	AccountID     uuid.UUID       `gorm:"type:uuid;not null;index:idx_ledger_account" json:"account_id"`
	EntryType     LedgerEntryType `gorm:"type:varchar(10);not null;check:entry_type IN ('debit','credit')" json:"ledger_entry_type"`
	Amount        float64         `gorm:"type:numeric(20,2);not null;check:amount >= 0" json:"amount"`
	CreatedAt     time.Time       `gorm:"not null;index:idx_ledger_created" json:"created_at"`

	// Relationships
	Transaction Transaction `gorm:"foreignKey:TransactionID;constraint:OnDelete:RESTRICT" json:"-"`
	Account     Account     `gorm:"foreignKey:AccountID;constraint:OnDelete:RESTRICT" json:"-"`
}

func (LedgerEntry) TableName() string {
	return "ledger_entries"
}

type AccountBalance struct {
	AccountID   uuid.UUID `json:"account_id"`
	Balance     float64   `json:"balance"`
	LastUpdated time.Time `json:"last_updated"`
}

// System account IDs (predefined)
var (
	SystemExternalAccountID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
)
