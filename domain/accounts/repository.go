package accounts

import (
	"context"
	"errors"
	"strconv"

	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountRepository interface {
	CreateAccount(ctx context.Context, account *models.Account) (*models.Account, error)
	FindAccountByID(ctx context.Context, accountID uuid.UUID) (*models.Account, error)
	GetAccountBalance(ctx context.Context, trx *gorm.DB, accountID uuid.UUID) (float64, error)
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

func (repo *accountRepository) GetAccountBalance(ctx context.Context, trx *gorm.DB, accountID uuid.UUID) (float64, error) {
	var result struct {
		Balance string `gorm:"name:balance"`
	}

	err := trx.WithContext(ctx).Raw(`
	SELECT COALESCE(SUM(
	CASE
	  WHEN entry_type = 'credit' THEN amount::numeric
		WHEN entry_type = 'debit' THEN -amount::numeric
		ELSE 0
	END
	), 0) as balance FROM ledger_entries WHERE account_id = ?
	`, accountID).Scan(&result).Error
	if err != nil {
		return 0, apperrors.NewDatabaseError("Failed to get account balance", err)
	}

	balance, err := strconv.ParseFloat(result.Balance, 64)
	if err != nil {
		return 0, apperrors.NewDatabaseError("Failed to convert balance to float", err)
	}

	return balance, nil
}

func (repo *accountRepository) GetAllAccounts(ctx context.Context) (*[]models.Account, error) {
	var accounts []models.Account

	if err := repo.db.WithContext(ctx).Find(&accounts).Error; err != nil {
		return nil, apperrors.NewDatabaseError("failed to find all accounts", err)
	}

	return &accounts, nil
}
