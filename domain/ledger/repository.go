package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LedgerEntryRepository interface {
	// CreateLedgerEntries(ctx context.Context, tx *gorm.DB, entries []models.LedgerEntry) error
	// CompleteTransaction(ctx context.Context, tx *gorm.DB, txID uuid.UUID) error
	// GetLedgerEntriesByTransaction(ctx context.Context, txID uuid.UUID) ([]models.LedgerEntry, error)
	// GetLedgerEntriesByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]models.LedgerEntry, error)
}

type ledgerEntryRepository struct {
	db *gorm.DB
}

func NewLedgerEntryRepository(db *gorm.DB) LedgerEntryRepository {
	return &ledgerEntryRepository{db: db}
}

type TransactionRepository interface {
	CompleteTransaction(ctx context.Context, tx *gorm.DB, txID uuid.UUID) error
	CreateTransaction(ctx context.Context, transaction *models.Transaction) (*models.Transaction, error)
	FindTransactionByUUID(ctx context.Context, txID uuid.UUID) (*models.Transaction, error)
	FindTransactionByIdempotencyKey(ctx context.Context, idempotencyKey string) (*models.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (repo *transactionRepository) BeginTx(ctx context.Context) *gorm.DB {
	return repo.db.WithContext(ctx).Begin()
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

func (repo *transactionRepository) FindTransactionByUUID(ctx context.Context, txID uuid.UUID) (*models.Transaction, error) {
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
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return &transaction, nil
}
