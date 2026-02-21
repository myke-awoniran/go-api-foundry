package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type LedgerEntryRepository interface {
	BeginTrx(ctx context.Context, isSerializable bool) *gorm.DB
	CreateLedgerEntries(ctx context.Context, tx *gorm.DB, entries *[]models.LedgerEntry) error
	GetAccountBalance(ctx context.Context, accountID uuid.UUID) (decimal.Decimal, error)
	GetAccountBalanceInTX(ctx context.Context, trx *gorm.DB, accountID uuid.UUID) (decimal.Decimal, error)
}

type ledgerEntryRepository struct {
	db *gorm.DB
}

type TransactionRepository interface {
	BeginTrx(ctx context.Context, isSerializable bool) *gorm.DB
	CompleteTransaction(ctx context.Context, tx *gorm.DB, txID uuid.UUID) error
	CreateTransaction(ctx context.Context, transaction *models.Transaction) (*models.Transaction, error)
	CreateTransactionInTX(ctx context.Context, tx *gorm.DB, transaction *models.Transaction) (*models.Transaction, error)
	FindTransactionByID(ctx context.Context, txID uuid.UUID) (*models.Transaction, error)
	FindTransactionByIdempotencyKey(ctx context.Context, idempotencyKey string) (*models.Transaction, error)
	FindTransactionsByAccountID(ctx context.Context, accountID uuid.UUID) (*[]models.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewLedgerEntryRepository(db *gorm.DB) LedgerEntryRepository {
	return &ledgerEntryRepository{db: db}
}

func (repo *ledgerEntryRepository) BeginTrx(ctx context.Context, isSerializable bool) *gorm.DB {
	trx := repo.db.WithContext(ctx).Begin()

	if isSerializable {
		trx.Exec("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
	}

	return trx
}

func (repo *ledgerEntryRepository) CreateLedgerEntries(ctx context.Context, tx *gorm.DB, entries *[]models.LedgerEntry) error {
	if len(*entries) == 0 {
		return apperrors.NewForbiddenError("No entries to create", nil)
	}

	totalCredits := decimal.Zero
	totalDebits := decimal.Zero

	for _, entry := range *entries {
		amount := entry.Amount.Decimal
		if amount.LessThan(decimal.Zero) {
			return apperrors.NewInvalidRequestError("An entry has a negative amount", nil)
		}

		switch entry.EntryType {
		case models.LedgerEntryTypeCredit:
			totalCredits = totalCredits.Add(amount)
		case models.LedgerEntryTypeDebit:
			totalDebits = totalDebits.Add(amount)
		}
	}

	if !totalCredits.Equal(totalDebits) {
		return apperrors.NewConflictError("Total credits and debits do not match", nil)
	}

	if err := tx.WithContext(ctx).Create(entries).Error; err != nil {
		return apperrors.NewDatabaseError("Failed to save entries", err)
	}

	return nil
}

func (repo *ledgerEntryRepository) GetAccountBalance(ctx context.Context, accountID uuid.UUID) (decimal.Decimal, error) {
	var result struct {
		Balance string `gorm:"name:balance"`
	}

	err := repo.db.WithContext(ctx).Raw(`
	SELECT COALESCE(SUM(
	CASE
	  WHEN entry_type = 'credit' THEN amount::numeric
		WHEN entry_type = 'debit' THEN -amount::numeric
		ELSE 0
	END
	), 0) as balance FROM ledger_entries WHERE account_id = ?
	`, accountID).Scan(&result).Error
	if err != nil {
		return decimal.Zero, apperrors.NewDatabaseError("Failed to get account balance", err)
	}

	balance, err := decimal.NewFromString(result.Balance)
	if err != nil {
		return decimal.Zero, apperrors.NewDatabaseError("Failed to convert balance to decimal", nil)
	}

	return balance, nil
}

func (repo *ledgerEntryRepository) GetAccountBalanceInTX(ctx context.Context, trx *gorm.DB, accountID uuid.UUID) (decimal.Decimal, error) {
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
		return decimal.Zero, apperrors.NewDatabaseError("Failed to get account balance", err)
	}

	balance, err := decimal.NewFromString(result.Balance)
	if err != nil {
		return decimal.Zero, apperrors.NewDatabaseError("Failed to convert balance to decimal", nil)
	}

	return balance, nil
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (repo *transactionRepository) BeginTrx(ctx context.Context, isSerializable bool) *gorm.DB {
	trx := repo.db.WithContext(ctx).Begin()

	if isSerializable {
		trx.Exec("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
	}

	return trx
}

func (r *transactionRepository) CompleteTransaction(ctx context.Context, tx *gorm.DB, txID uuid.UUID) error {
	result := tx.WithContext(ctx).Model(&models.Transaction{}).Where("id = ?", txID).Updates(map[string]interface{}{
		"status":       models.TransactionStatusCompleted,
		"completed_at": time.Now(),
	})

	if result.Error != nil {
		return apperrors.NewDatabaseError("faiiled to mark transaction as complete", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("transaction not found", nil)
	}

	return nil
}

func (repo *transactionRepository) CreateTransaction(ctx context.Context, transaction *models.Transaction) (*models.Transaction, error) {
	if err := repo.db.WithContext(ctx).Create(transaction).Error; err != nil {
		if apperrors.IsDuplicateKeyError(err) {
			return nil, apperrors.NewConflictError("idempotency key already exists", err)
		}
		return nil, apperrors.NewDatabaseError("failed to create transaction", err)
	}

	return transaction, nil
}

func (repo *transactionRepository) CreateTransactionInTX(ctx context.Context, tx *gorm.DB, transaction *models.Transaction) (*models.Transaction, error) {
	if err := tx.WithContext(ctx).Create(transaction).Error; err != nil {
		if apperrors.IsDuplicateKeyError(err) {
			return nil, apperrors.NewConflictError("idempotency key already exists", err)
		}
		return nil, apperrors.NewDatabaseError("failed to create transaction", err)
	}

	return transaction, nil
}

func (repo *transactionRepository) FindTransactionByID(ctx context.Context, txID uuid.UUID) (*models.Transaction, error) {
	var transaction models.Transaction

	if err := repo.db.WithContext(ctx).First(&transaction, "id = ?", txID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("transaction not found by uuid", err)
		}
		return nil, apperrors.NewDatabaseError("failed to get transaction", err)
	}

	return &transaction, nil
}

func (repo *transactionRepository) FindTransactionByIdempotencyKey(ctx context.Context, idempotencyKey string) (*models.Transaction, error) {
	var transaction models.Transaction

	if err := repo.db.WithContext(ctx).First(&transaction, "idempotency_key = ?", idempotencyKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("transaction not found", err)
		}
		return nil, apperrors.NewDatabaseError("failed to get transaction", err)
	}

	return &transaction, nil
}

func (repo *transactionRepository) FindTransactionsByAccountID(ctx context.Context, accountID uuid.UUID) (*[]models.Transaction, error) {
	var transactions []models.Transaction

	rawQuery := "metadata->>'account_id' = ? OR metadata->>'from_account_id' = ? OR metadata->>'to_account_id' = ?"
	fmt.Println(rawQuery)
	err := repo.db.WithContext(ctx).Model(&models.Transaction{}).Preload("LedgerEntries").Where(rawQuery, accountID, accountID, accountID).Find(&transactions).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &transactions, nil
		}
		return nil, err
	}

	return &transactions, nil
}
