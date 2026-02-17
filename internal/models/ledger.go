package models

import (
	"time"
)

// AccountType differentiates system accounts from user accounts.
type AccountType string
type EntryType string

type ClerkType string

type AssetType string

type IdempotencyStatus string

type ActivityStatus string

const (
	ActivityStatusActive   ActivityStatus = "ACTIVE"
	ActivityStatusDisabled ActivityStatus = "DISABLED"
)

const (
	ClerkTypeWithdrawal ClerkType = "WITHDRAWAL"
	ClerkTypeDeposit    ClerkType = "DEPOSIT"
	ClerkTypeTransfer   ClerkType = "TRANSFER"
)

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

const (
	AccountTypeUser   AccountType = "USER"
	AccountTypeSystem AccountType = "SYSTEM"
)

const (
	AssetTypeFiat      AssetType = "FIAT"
	AssetTypeCrypto    AssetType = "CRYPTO"
	AssetTypeCommodity AssetType = "COMMODITY"
	AssetTypeInternal  AssetType = "INTERNAL"
)

const (
	IdempotencyStatusPending   IdempotencyStatus = "PENDING"
	IdempotencyStatusCompleted IdempotencyStatus = "COMPLETED"
)

type AssetSymbol string

const (
	AssetSymbolUSD AssetSymbol = "USD"
	AssetSymbolEUR AssetSymbol = "EUR"
	AssetSymbolGBP AssetSymbol = "GBP"
	AssetSymbolBTC AssetSymbol = "BTC"
	AssetSymbolETH AssetSymbol = "ETH"
)

// NOTE: this solution is just to be around minimalist Ledger Implementation.
//In a real world application, I will consider a multi wallet support, by adding userAssetID, and Assets
// Here a single asset is supported.

type Account struct {
	ID        string      `gorm:"primaryKey;type:text"`
	Name      string      `gorm:"not null"`
	Type      AccountType `gorm:"not null;type:text"`
	CreatedAt time.Time   `gorm:"not null"`
}

// system-wide multi-asset support, this is for tracking the supported assets in the system, and their status (e.g., if we want to disable a specific asset due to fraud activity, we can do it here)
type Asset struct {
	ID                 string         `gorm:"primaryKey;type:text"`
	AssetType          AssetType      `gorm:"not null;type:text;index:idx_asset_symbol_type,unique"`
	Symbol             AssetSymbol    `gorm:"not null;type:text;uniqueIndex;index:idx_asset_symbol_type,unique"`
	WithdrawalActivity ActivityStatus `gorm:"not null;type:text;default:'ACTIVE'"`
	DepositActivity    ActivityStatus `gorm:"not null;type:text;default:'ACTIVE'"`
	CreatedAt          time.Time      `gorm:"not null"`
	UpdatedAt          time.Time      `gorm:"not null"`
}

// this is specifically for user accounts, system accounts will not have this table, and will be assumed to have a single asset (e.g., USD)
// why this separatly... in my experience, you let users have different assets, and you want to control each asset per user.
// e.g if you notice a fraud activity on a specific asset, you can disable that asset for the user, without affecting other assets, and you can also have different balance for each asset.
type AccountAsset struct {
	ID                 string         `gorm:"primaryKey;type:text"`
	UserID             string         `gorm:"not null;type:text;index:idx_user_asset,unique"`
	AssetID            string         `gorm:"not null;type:text;index:idx_user_asset,unique"`
	DepositActivity    ActivityStatus `gorm:"not null;type:text;default:'ACTIVE'"`
	WithdrawalActivity ActivityStatus `gorm:"not null;type:text;default:'ACTIVE'"`
	AvailableBalance   int64          `gorm:"not null;default:0"`
	PendingBalance     int64          `gorm:"not null;default:0"`
	CreatedAt          time.Time      `gorm:"not null"`
	UpdatedAt          time.Time      `gorm:"not null"`
}

type Transaction struct {
	ID             string    `gorm:"primaryKey;type:text"`
	Reference      string    `gorm:"type:text;index"`
	EntryType      EntryType `gorm:"not null;type:text"`
	AssetID        string    `gorm:"not null;type:text"`
	ClerkType      ClerkType `gorm:"not null;type:text"`
	Amount         int64     `gorm:"not null"`
	Fee            int64     `gorm:"not null"`
	Provider       string    `gorm:"not null;type:text"` /// in case of external transactions, this field can be used to track the provider (e.g., "Stripe", "PayPal")
	Network        string    `gorm:"not null;type:text"` /// in blockchain transactions, this can be used to track the network (e.g., "Ethereum", "Bitcoin")
	IdempotencyKey string    `gorm:"type:text;index"`
	AccountID      string    `gorm:"not null;type:text"`
	CreatedAt      time.Time `gorm:"not null"`
}

// Ledger Entry is immutable once logged.
// AvailableBalance and PendingBalance are immutable snapshots.
// They MUST be calculated inside the same transaction as entry insertion.
// They MUST NEVER be updated after insertion.
type LedgerEntry struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement"`
	TransactionID    string    `gorm:"not null;type:text;index"`
	AccountID        string    `gorm:"not null;type:text;index"`
	EntryType        EntryType `gorm:"not null;type:text"`
	ClerkType        ClerkType `gorm:"not null;type:text"`
	AvailableDelta   int64     `gorm:"not null"`
	PendingDelta     int64     `gorm:"not null"`
	AvailableBalance int64     `gorm:"not null"` // Note: this is not mutable. it's to show the balance after the changes has occurred
	PendingBalance   int64     `gorm:"not null"` // same thing here... this is to show the pending balance after the changes has occurred
	Currency         string    `gorm:"not null;type:text"`
	CreatedAt        time.Time `gorm:"not null"`
}

type IdempotencyRecord struct {
	Key           string            `gorm:"primaryKey;type:text"`
	Status        IdempotencyStatus `gorm:"not null;type:text"`
	TransactionID string            `gorm:"type:text;index"`
	CreatedAt     time.Time         `gorm:"not null"`
}
