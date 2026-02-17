package ledger

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/akeren/go-api-foundry/internal/models"
)

type LedgerRepository interface {
	EnsureSystemAccounts(ctx context.Context) error
	CreateAccount(ctx context.Context, account *models.Account) error
	GetAccount(ctx context.Context, accountID string) (*models.Account, error)
	LockAccounts(ctx context.Context, tx *gorm.DB, accountIDs []string) error
	GetBalance(ctx context.Context, tx *gorm.DB, accountID, currency string) (int64, error)
	CreateIdempotency(ctx context.Context, tx *gorm.DB, rec *models.IdempotencyRecord) error
	GetIdempotency(ctx context.Context, ctxDB *gorm.DB, key string) (*models.IdempotencyRecord, error)
	MarkIdempotencyCompleted(ctx context.Context, tx *gorm.DB, key, txnID string) error
	CreateTransaction(ctx context.Context, tx *gorm.DB, txn *models.Transaction, entries []models.LedgerEntry) error
	GetTransactionWithEntries(ctx context.Context, txnID string) (*models.Transaction, []models.LedgerEntry, error)
	ListTransactionsByAccount(ctx context.Context, accountID string, limit, offset int) ([]models.Transaction, error)
}

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepository{db: db}
}

func (r *ledgerRepository) EnsureSystemAccounts(ctx context.Context) error {
	// Create system accounts deterministically if missing.
	systems := []models.Account{
		{ID: ExternalFundingAccountID, Name: "External Funding", Type: models.AccountTypeSystem},
		{ID: TreasuryAccountID, Name: "Treasury", Type: models.AccountTypeSystem},
	}

	for _, a := range systems {
		var existing models.Account
		err := r.db.WithContext(ctx).First(&existing, "id = ?", a.ID).Error
		if err == nil {
			continue
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := r.db.WithContext(ctx).Create(&a).Error; err != nil {
				return apperrors.NewDatabaseError("failed to create system account", err)
			}
			continue
		}
		return apperrors.NewDatabaseError("failed to query system account", err)
	}
	return nil
}

func (r *ledgerRepository) CreateAccount(ctx context.Context, account *models.Account) error {
	if err := r.db.WithContext(ctx).Create(account).Error; err != nil {
		if apperrors.IsDuplicateKeyError(err) {
			return apperrors.NewConflictError("account already exists", err)
		}
		return apperrors.NewDatabaseError("failed to create account", err)
	}
	return nil
}

func (r *ledgerRepository) GetAccount(ctx context.Context, accountID string) (*models.Account, error) {
	var a models.Account
	err := r.db.WithContext(ctx).First(&a, "id = ?", accountID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("account not found", err)
		}
		return nil, apperrors.NewDatabaseError("failed to fetch account", err)
	}
	return &a, nil
}

func (r *ledgerRepository) LockAccounts(ctx context.Context, tx *gorm.DB, accountIDs []string) error {
	if len(accountIDs) == 0 {
		return nil
	}
	// Deterministic ordering prevents deadlocks across concurrent transfers.
	sorted := make([]string, 0, len(accountIDs))
	seen := map[string]bool{}
	for _, id := range accountIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		sorted = append(sorted, id)
	}
	// simple lexical sort without importing sort (keep deps minimal)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if strings.Compare(sorted[i], sorted[j]) > 0 {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	var rows []models.Account
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Find(&rows, "id IN ?", sorted).Error
	if err != nil {
		return apperrors.NewDatabaseError("failed to lock accounts", err)
	}
	if len(rows) != len(sorted) {
		return apperrors.NewNotFoundError("one or more accounts not found", sql.ErrNoRows)
	}
	return nil
}

func (r *ledgerRepository) GetBalance(ctx context.Context, tx *gorm.DB, accountID, currency string) (int64, error) {
	// Balance derived from ledger entries.
	// credit increases; debit decreases.
	var balance sql.NullInt64
	err := tx.WithContext(ctx).
		Raw(`
			SELECT COALESCE(SUM(
				CASE WHEN direction = 'credit' THEN amount ELSE -amount END
			), 0) AS balance
			FROM ledger_entries
			WHERE account_id = ? AND currency = ?
		`, accountID, currency).
		Scan(&balance).Error
	if err != nil {
		return 0, apperrors.NewDatabaseError("failed to compute balance", err)
	}
	if !balance.Valid {
		return 0, nil
	}
	return balance.Int64, nil
}

func (r *ledgerRepository) CreateIdempotency(ctx context.Context, tx *gorm.DB, rec *models.IdempotencyRecord) error {
	err := tx.WithContext(ctx).Create(rec).Error
	if err != nil {
		if apperrors.IsDuplicateKeyError(err) {
			return apperrors.NewConflictError("idempotency key already used", err)
		}
		return apperrors.NewDatabaseError("failed to create idempotency record", err)
	}
	return nil
}

func (r *ledgerRepository) GetIdempotency(ctx context.Context, ctxDB *gorm.DB, key string) (*models.IdempotencyRecord, error) {
	var rec models.IdempotencyRecord
	err := ctxDB.WithContext(ctx).First(&rec, "key = ?", key).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("idempotency key not found", err)
		}
		return nil, apperrors.NewDatabaseError("failed to fetch idempotency record", err)
	}
	return &rec, nil
}

func (r *ledgerRepository) MarkIdempotencyCompleted(ctx context.Context, tx *gorm.DB, key, txnID string) error {
	err := tx.WithContext(ctx).
		Model(&models.IdempotencyRecord{}).
		Where("key = ?", key).
		Updates(map[string]any{"transaction_id": txnID, "status": models.IdempotencyStatusCompleted}).Error
	if err != nil {
		return apperrors.NewDatabaseError("failed to finalize idempotency record", err)
	}
	return nil
}

func (r *ledgerRepository) CreateTransaction(ctx context.Context, tx *gorm.DB, txn *models.Transaction, entries []models.LedgerEntry) error {
	if err := tx.WithContext(ctx).Create(txn).Error; err != nil {
		return apperrors.NewDatabaseError("failed to create transaction", err)
	}
	for i := range entries {
		entries[i].TransactionID = txn.ID
	}
	if err := tx.WithContext(ctx).Create(&entries).Error; err != nil {
		return apperrors.NewDatabaseError("failed to create ledger entries", err)
	}
	return nil
}

func (r *ledgerRepository) GetTransactionWithEntries(ctx context.Context, txnID string) (*models.Transaction, []models.LedgerEntry, error) {
	var txn models.Transaction
	if err := r.db.WithContext(ctx).First(&txn, "id = ?", txnID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, apperrors.NewNotFoundError("transaction not found", err)
		}
		return nil, nil, apperrors.NewDatabaseError("failed to fetch transaction", err)
	}
	var entries []models.LedgerEntry
	if err := r.db.WithContext(ctx).Order("id asc").Find(&entries, "transaction_id = ?", txnID).Error; err != nil {
		return nil, nil, apperrors.NewDatabaseError("failed to fetch entries", err)
	}
	return &txn, entries, nil
}

func (r *ledgerRepository) ListTransactionsByAccount(ctx context.Context, accountID string, limit, offset int) ([]models.Transaction, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	// Join entries -> transactions; distinct on txn id.
	var txns []models.Transaction
	err := r.db.WithContext(ctx).
		Table("ledger_transactions").
		Select("ledger_transactions.*").
		Joins("JOIN ledger_entries ON ledger_entries.transaction_id = ledger_transactions.id").
		Where("ledger_entries.account_id = ?", accountID).
		Group("ledger_transactions.id").
		Order("ledger_transactions.created_at desc").
		Limit(limit).
		Offset(offset).
		Scan(&txns).Error
	if err != nil {
		return nil, apperrors.NewDatabaseError("failed to list transactions", err)
	}
	return txns, nil
}
