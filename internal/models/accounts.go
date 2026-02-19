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
	ID   uuid.UUID   `gorm:"type:uuid;primaryKey;unique;index;not null" json:"account_id"`
	Type AccountType `gorm:"type:varchar(50);not null" json:"account_type"`
}

func (Account) TableName() string {
	return "accounts"
}

func (acc *Account) BeforeCreate(tx *gorm.DB) error {
	if acc.ID == uuid.Nil {
		acc.ID = uuid.New()
	}
	return nil
}
