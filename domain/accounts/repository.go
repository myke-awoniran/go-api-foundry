package accounts

import (
	"context"
	"errors"

	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountRepository interface {
	CreateAccount(ctx context.Context, account *models.Account) (*models.Account, error)
	FindAccountByID(ctx context.Context, accountID uuid.UUID) (*models.Account, error)
	GetAllAccounts(ctx context.Context) (*[]models.Account, error)
}

type accountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (repo *accountRepository) CreateAccount(ctx context.Context, account *models.Account) (*models.Account, error) {
	if err := repo.db.WithContext(ctx).Create(account).Error; err != nil {
		return nil, apperrors.NewDatabaseError("failed to create account", err)
	}

	return account, nil
}

func (repo *accountRepository) FindAccountByID(ctx context.Context, accountID uuid.UUID) (*models.Account, error) {
	var account models.Account

	if err := repo.db.WithContext(ctx).First(&account, accountID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("account not found", err)
		}
		return nil, apperrors.NewDatabaseError("failed to find account by uuid", err)
	}
	return &account, nil
}

func (repo *accountRepository) GetAllAccounts(ctx context.Context) (*[]models.Account, error) {
	var accounts []models.Account

	if err := repo.db.WithContext(ctx).Find(&accounts).Error; err != nil {
		return nil, apperrors.NewDatabaseError("failed to find all accounts", err)
	}

	return &accounts, nil
}
