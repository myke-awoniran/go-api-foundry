package models

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type DecimalValue struct {
	decimal.Decimal
}

func (d *DecimalValue) Scan(value interface{}) error {
	if value == nil {
		d.Decimal = decimal.Zero
		return nil
	}

	switch v := value.(type) {
	case []byte:
		val, err := decimal.NewFromString(string(v))
		if err != nil {
			return err
		}
		d.Decimal = val
		return nil
	case string:
		val, err := decimal.NewFromString(v)
		if err != nil {
			return err
		}
		d.Decimal = val
		return nil
	case float64:
		d.Decimal = decimal.NewFromFloat(v)
		return nil
	case int64:
		d.Decimal = decimal.NewFromInt(v)
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into DecimalValue", value)
	}
}

func (d DecimalValue) Value() (driver.Value, error) {
	return d.Decimal.String(), nil
}

func (DecimalValue) GormDataType() string {
	return "numeric(20,2)"
}

type LedgerEntryType string

const (
	LedgerEntryTypeCredit LedgerEntryType = "credit"
	LedgerEntryTypeDebit  LedgerEntryType = "debit"
)

type LedgerEntry struct {
	gorm.Model
	ID            int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TransactionID uuid.UUID       `gorm:"type:uuid;not null;index:idx_ledger_transaction" json:"transaction_id"`
	AccountID     uuid.UUID       `gorm:"type:uuid;not null;index:idx_ledger_account_id" json:"account_id"`
	EntryType     LedgerEntryType `gorm:"type:varchar(10);not null;check:entry_type IN ('debit','credit')" json:"entry_type"`
	Amount        DecimalValue    `gorm:"type:numeric(20,2);not null;check:amount >= 0" json:"amount"`
}

func (LedgerEntry) TableName() string {
	return "ledger_entries"
}

type AccountBalance struct {
	AccountID   uuid.UUID    `json:"account_id"`
	Balance     DecimalValue `json:"balance"`
	LastUpdated time.Time    `json:"last_updated"`
}

// System account IDs (predefined)
var (
	SystemExternalAccountID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
)
