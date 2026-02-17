package ledger

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/akeren/go-api-foundry/internal/log"
	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	// System accounts. These IDs are stable and created on startup if missing.
	ExternalFundingAccountID = "system:external"
	TreasuryAccountID        = "system:treasury"
	DefaultCurrency          = "USD"
)

type LedgerService interface {
	Init(ctx context.Context) error
	CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error)
	GetBalance(ctx context.Context, accountID, currency string) (*BalanceResponse, error)
	Deposit(ctx context.Context, idempotencyKey string, req *DepositRequest) (*TransactionResponse, error)
	Withdraw(ctx context.Context, idempotencyKey string, req *WithdrawRequest) (*TransactionResponse, error)
	Transfer(ctx context.Context, idempotencyKey string, req *TransferRequest) (*TransactionResponse, error)
	GetTransaction(ctx context.Context, txnID string) (*TransactionResponse, error)
	ListAccountTransactions(ctx context.Context, accountID string, limit, offset int) ([]TransactionResponse, error)
}

type ledgerService struct {
	logger *log.Logger
	db     *gorm.DB
	repo   LedgerRepository
}

func NewLedgerService(logger *log.Logger, db *gorm.DB, repo LedgerRepository) LedgerService {
	return &ledgerService{logger: logger, db: db, repo: repo}
}

func (s *ledgerService) Init(ctx context.Context) error {
	return s.repo.EnsureSystemAccounts(ctx)
}

func normalizeCurrency(cur string) string {
	cur = strings.TrimSpace(strings.ToUpper(cur))
	if cur == "" {
		return DefaultCurrency
	}
	return cur
}

func (s *ledgerService) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	a := &models.Account{ID: id, Name: strings.TrimSpace(req.Name), Type: models.AccountTypeUser, CreatedAt: now}
	if a.Name == "" {
		return nil, apperrors.NewInvalidRequestError("name is required", nil)
	}
	if err := s.repo.CreateAccount(ctx, a); err != nil {
		return nil, err
	}
	return &CreateAccountResponse{AccountID: a.ID, Name: a.Name, CreatedAt: a.CreatedAt}, nil
}

func (s *ledgerService) GetBalance(ctx context.Context, accountID, currency string) (*BalanceResponse, error) {
	currency = normalizeCurrency(currency)
	// Ensure account exists.
	if _, err := s.repo.GetAccount(ctx, accountID); err != nil {
		return nil, err
	}
	bal, err := s.repo.GetBalance(ctx, s.db, accountID, currency)
	if err != nil {
		return nil, err
	}
	return &BalanceResponse{AccountID: accountID, Balance: bal, Currency: currency}, nil
}

func (s *ledgerService) Deposit(ctx context.Context, idempotencyKey string, req *DepositRequest) (*TransactionResponse, error) {
	if idempotencyKey == "" {
		return nil, apperrors.NewInvalidRequestError("Idempotency-Key header is required", nil)
	}
	cur := normalizeCurrency(req.Currency)

	// Ensure destination account exists.
	if _, err := s.repo.GetAccount(ctx, req.AccountID); err != nil {
		return nil, err
	}

	// Idempotent + atomic.
	return s.runMoneyMovement(ctx, idempotencyKey, []string{TreasuryAccountID, req.AccountID}, func(tx *gorm.DB) (string, error) {
		txnID := uuid.NewString()
		now := time.Now().UTC()
		txn := &models.Transaction{ID: txnID, EntryType: models.EntryTypeCredit, ClerkType: models.ClerkTypeDeposit, Amount: req.Amount, Currency: cur, IdempotencyKey: idempotencyKey, CreatedAt: now}
		entries := []models.LedgerEntry{
			{AccountID: TreasuryAccountID, EntryType: models.EntryTypeDebit, AvailableDelta: -req.Amount, Currency: cur, CreatedAt: now},
			{AccountID: req.AccountID, EntryType: models.EntryTypeCredit, AvailableDelta: req.Amount, Currency: cur, CreatedAt: now},
		}
		if err := s.repo.CreateTransaction(ctx, tx, txn, entries); err != nil {
			return "", err
		}
		if err := s.repo.MarkIdempotencyCompleted(ctx, tx, idempotencyKey, txnID); err != nil {
			return "", err
		}
		return txnID, nil
	})
}

func (s *ledgerService) Withdraw(ctx context.Context, idempotencyKey string, req *WithdrawRequest) (*TransactionResponse, error) {
	if idempotencyKey == "" {
		return nil, apperrors.NewInvalidRequestError("Idempotency-Key header is required", nil)
	}
	cur := normalizeCurrency(req.Currency)
	if _, err := s.repo.GetAccount(ctx, req.AccountID); err != nil {
		return nil, err
	}

	return s.runMoneyMovement(ctx, idempotencyKey, []string{req.AccountID, TreasuryAccountID}, func(tx *gorm.DB) (string, error) {
		bal, err := s.repo.GetBalance(ctx, tx, req.AccountID, cur)
		if err != nil {
			return "", err
		}
		if bal < req.Amount {
			return "", apperrors.NewConflictError("insufficient funds", nil)
		}

		txnID := uuid.NewString()
		now := time.Now().UTC()
		txn := &models.Transaction{ID: txnID, EntryType: models.EntryTypeDebit, ClerkType: models.ClerkTypeWithdrawal, Amount: req.Amount, Currency: cur, IdempotencyKey: idempotencyKey, CreatedAt: now}
		entries := []models.LedgerEntry{
			{AccountID: req.AccountID, EntryType: models.EntryTypeDebit, ClerkType: models.ClerkTypeWithdrawal, AvailableDelta: -req.Amount, Currency: cur, CreatedAt: now},
			{AccountID: TreasuryAccountID, EntryType: models.EntryTypeCredit, ClerkType: models.ClerkTypeDeposit, AvailableDelta: req.Amount, Currency: cur, CreatedAt: now},
		}

		if err := s.repo.CreateTransaction(ctx, tx, txn, entries); err != nil {
			return "", err
		}
		if err := s.repo.MarkIdempotencyCompleted(ctx, tx, idempotencyKey, txnID); err != nil {
			return "", err
		}
		return txnID, nil
	})
}

func (s *ledgerService) Transfer(ctx context.Context, idempotencyKey string, req *TransferRequest) (*TransactionResponse, error) {
	if idempotencyKey == "" {
		return nil, apperrors.NewInvalidRequestError("Idempotency-Key header is required", nil)
	}
	cur := normalizeCurrency(req.Currency)
	if req.FromAccountID == req.ToAccountID {
		return nil, apperrors.NewInvalidRequestError("from_account_id and to_account_id must differ", nil)
	}
	if _, err := s.repo.GetAccount(ctx, req.FromAccountID); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetAccount(ctx, req.ToAccountID); err != nil {
		return nil, err
	}

	return s.runMoneyMovement(ctx, idempotencyKey, []string{req.FromAccountID, req.ToAccountID}, func(tx *gorm.DB) (string, error) {
		bal, err := s.repo.GetBalance(ctx, tx, req.FromAccountID, cur)
		if err != nil {
			return "", err
		}
		if bal < req.Amount {
			return "", apperrors.NewConflictError("insufficient funds", nil)
		}

		txnID := uuid.NewString()
		now := time.Now().UTC()
		txn := &models.Transaction{ID: txnID, EntryType: models.EntryTypeDebit, ClerkType: models.ClerkTypeTransfer, Amount: req.Amount, Currency: cur, IdempotencyKey: idempotencyKey, CreatedAt: now}
		entries := []models.LedgerEntry{
			{AccountID: req.FromAccountID, EntryType: models.EntryTypeDebit, AvailableDelta: -req.Amount, Currency: cur, CreatedAt: now},
			{AccountID: req.ToAccountID, EntryType: models.EntryTypeCredit, AvailableDelta: req.Amount, Currency: cur, CreatedAt: now},
		}
		if err := s.repo.CreateTransaction(ctx, tx, txn, entries); err != nil {
			return "", err
		}
		if err := s.repo.MarkIdempotencyCompleted(ctx, tx, idempotencyKey, txnID); err != nil {
			return "", err
		}
		return txnID, nil
	})
}

func (s *ledgerService) runMoneyMovement(ctx context.Context, idempotencyKey string, lockAccountIDs []string, fn func(tx *gorm.DB) (string, error)) (*TransactionResponse, error) {
	// First try to short-circuit if the key already completed.
	if rec, err := s.repo.GetIdempotency(ctx, s.db, idempotencyKey); err == nil {
		if rec.Status == models.IdempotencyStatusCompleted && rec.TransactionID != "" {
			return s.GetTransaction(ctx, rec.TransactionID)
		}
	}

	var createdTxnID string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create idempotency record. If it exists concurrently, we fall back to fetching below.
		if err := s.repo.CreateIdempotency(ctx, tx, &models.IdempotencyRecord{Key: idempotencyKey, Status: models.IdempotencyStatusPending, CreatedAt: time.Now().UTC()}); err != nil {
			if apperrors.GetErrorType(err) == apperrors.ErrorTypeConflict {
				return err
			}
			return err
		}

		// Lock involved accounts in a deterministic order.
		if err := s.repo.LockAccounts(ctx, tx, lockAccountIDs); err != nil {
			return err
		}

		id, err := fn(tx)
		if err != nil {
			return err
		}
		createdTxnID = id
		return nil
	})

	if err != nil {
		// If idempotency key conflict, return the already-created transaction.
		if apperrors.GetErrorType(err) == apperrors.ErrorTypeConflict {
			rec, recErr := s.repo.GetIdempotency(ctx, s.db, idempotencyKey)
			if recErr == nil && rec.TransactionID != "" {
				return s.GetTransaction(ctx, rec.TransactionID)
			}
		}
		return nil, err
	}

	if createdTxnID == "" {
		return nil, apperrors.NewInternalServerError("transaction commit failed", errors.New("missing transaction id"))
	}
	return s.GetTransaction(ctx, createdTxnID)
}

func (s *ledgerService) GetTransaction(ctx context.Context, txnID string) (*TransactionResponse, error) {
	txn, entries, err := s.repo.GetTransactionWithEntries(ctx, txnID)
	if err != nil {
		return nil, err
	}
	resp := &TransactionResponse{
		TransactionID:  txn.ID,
		EntryType:      txn.EntryType,
		ClerkType:      txn.ClerkType,
		Amount:         txn.Amount,
		Currency:       txn.Currency,
		IdempotencyKey: txn.IdempotencyKey,
		CreatedAt:      txn.CreatedAt,
	}
	acctSet := map[string]bool{}
	for _, e := range entries {
		resp.Entries = append(resp.Entries, LedgerEntryDTO{AccountID: e.AccountID, EntryType: e.EntryType, ClerkType: e.ClerkType, AvailableDelta: e.AvailableDelta, Currency: e.Currency})
		acctSet[e.AccountID] = true
	}
	for id := range acctSet {
		resp.RelatedAccounts = append(resp.RelatedAccounts, id)
	}
	return resp, nil
}

func (s *ledgerService) ListAccountTransactions(ctx context.Context, accountID string, limit, offset int) ([]TransactionResponse, error) {
	// Ensure account exists.
	if _, err := s.repo.GetAccount(ctx, accountID); err != nil {
		return nil, err
	}
	txns, err := s.repo.ListTransactionsByAccount(ctx, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	res := make([]TransactionResponse, 0, len(txns))
	for _, t := range txns {
		tr, err := s.GetTransaction(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		res = append(res, *tr)
	}
	return res, nil
}
