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
	AccountUUID uuid.UUID   `gorm:"type:uuid;unique;index;not null" json:"account_id"`
	Balance     float64     `gorm:"not null;default:0" json:"balance"`
	Type        AccountType `gorm:"type:varchar(50);not null" json:"account_type"`
}

func (Account) TableName() string {
	return "accounts"
}

func (acc *Account) BeforeCreate(tx *gorm.DB) error {
	if acc.AccountUUID == uuid.Nil {
		acc.AccountUUID = uuid.New()
	}
	return nil
}
