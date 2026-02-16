package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountType string

const (
	AccountTypeUser           AccountType = "user"
	AccountTypeSystemExternal AccountType = "system_external"
	AccountTypeSystemTreasury AccountType = "system_treasury"
)

type Account struct {
	gorm.Model
	AccountNumber uuid.UUID `gorm:"type:uuid;unique;index;not null" json:"account_number"`
	Balance       float64
}

func (Account) TableName() string {
	return "accounts"
}

func (acc *Account) BeforeCreate(tx *gorm.DB) error {
	if acc.AccountNumber == uuid.Nil {
		acc.AccountNumber = uuid.New()
	}
	return nil
}
