package accounts

import (
	"context"

	"github.com/akeren/go-api-foundry/internal/models"
	"gorm.io/gorm"
)

type AccountRepository interface {
	CreateAccount(ctx context.Context, accountType models.AccountType) (*models.Account, error)
	GetAccount(ctx context.Context, accountID uint) (*models.Account, error)
	GetAccountBalance(ctx context.Context, accountID uint) (float64, error)
}

type accountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (repo *accountRepository) CreateAccount(ctx context.Context, accountType models.AccountType) (*models.Account, error) {
	return nil, nil
}

func (repo *accountRepository) GetAccount(ctx context.Context, accountID uint) (*models.Account, error) {
	return nil, nil
}

func (repo *accountRepository) GetAccountBalance(ctx context.Context, accountID uint) (float64, error) {
	return 0, nil
}
