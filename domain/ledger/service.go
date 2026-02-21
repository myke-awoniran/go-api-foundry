package ledger

import (
	"context"
	"time"

	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/internal/log"
	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type LedgerService interface {
	Deposit(ctx context.Context, req *DepositRequest) (*DepositResponse, error)
	GetAccountBalance(ctx context.Context, accountID uuid.UUID) (*AccountBalanceResponse, error)
	GetTransactionHistory(ctx context.Context, req *TransactionHistoryRequest) (*TransactionHistoryResponse, error)
	Transfer(ctx context.Context, req *TransferRequest) (*TransferResponse, error)
	Withdraw(ctx context.Context, req *WithdrawalRequest) (*WithdrawalResponse, error)
}

type ledgerService struct {
	logger                *log.Logger
	accountRepository     accounts.AccountRepository
	ledgerEntryRepository LedgerEntryRepository
	transactionRepository TransactionRepository
}

func NewLedgerService(
	logger *log.Logger,
	accountRepository accounts.AccountRepository,
	ledgerEntryRepository LedgerEntryRepository,
	transactionRepository TransactionRepository,
) LedgerService {
	return &ledgerService{
		logger:                logger,
		accountRepository:     accountRepository,
		ledgerEntryRepository: ledgerEntryRepository,
		transactionRepository: transactionRepository,
	}
}

func (s *ledgerService) Deposit(ctx context.Context, req *DepositRequest) (*DepositResponse, error) {
	/**
	1. ensure the amount is not negative
	2. check for existing transaction with idempotency key
	3. proceed if thre is no existing transaction with the idempotency key
	4. verify that the account exists
	5. begin db transaction
	6. if there is an idempotency conflict return the transaction with the idempotency key
	7. start a db transaction
	8. create a ledger entry that debits the system external account
	9. create another ledger entry that credits the user's account
	10. save the ledger entries as part of the db transaction
	11. mark the transaction as completed as part of the db transaction
	12. commit the transaction
	13. return a DepositResponse
	*/
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	amount := decimal.NewFromFloat(req.Amount)

	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, errors.NewInvalidRequestError("Invalid deposit amount", nil)
	}

	_, err := s.transactionRepository.FindTransactionByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		logger.Error("Transaction with idempotency key already exists", "idempotency_key", req.IdempotencyKey)
		return nil, errors.NewInvalidRequestError("Transaction with idempotency key already exists", nil)
	}
	if errors.GetErrorType(err) != errors.ErrorTypeNotFound {
		logger.Error("Failed to find transaction by idempotency key", "error", err.Error())
		return nil, errors.NewDatabaseError(err.Error(), err)
	}

	_, err = s.accountRepository.FindAccountByID(ctx, req.AccountID)
	if err != nil {
		logger.Error("Account does not exist")
		return nil, errors.NewInvalidRequestError("invalid account uuid", err)
	}

	metadata := models.TransactionMetadata{
		"account_id": req.AccountID,
		"amount":     amount.String(),
	}
	transaction, err := s.transactionRepository.CreateTransaction(ctx, &models.Transaction{
		IdempotencyKey:  req.IdempotencyKey,
		TransactionType: models.TransactionTypeDeposit,
		Status:          models.TransactionStatusPending,
		Metadata:        metadata,
	})
	if err != nil {
		// add a condition here that handles a conflict error due to an idempotency key already existing
		return nil, err
	}

	dbTrx := s.ledgerEntryRepository.BeginTrx(ctx, false)
	defer func() {
		if r := recover(); r != nil {
			dbTrx.Rollback()
			panic(r)
		}
	}()

	entries := []models.LedgerEntry{
		{
			TransactionID: transaction.ID,
			AccountID:     models.SystemExternalAccountID,
			EntryType:     models.LedgerEntryTypeDebit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
		{
			TransactionID: transaction.ID,
			AccountID:     req.AccountID,
			EntryType:     models.LedgerEntryTypeCredit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
	}
	if err := s.ledgerEntryRepository.CreateLedgerEntries(ctx, dbTrx, &entries); err != nil {
		dbTrx.Rollback()
		return nil, errors.NewAppError("failed to create ledger entries", "", err)
	}

	// Mark transaction as completed
	if err := s.transactionRepository.CompleteTransaction(ctx, dbTrx, transaction.ID); err != nil {
		dbTrx.Rollback()
		return nil, errors.NewAppError("failed to complete transaction", "", err)
	}

	// Commit GORM transaction
	if err := dbTrx.Commit().Error; err != nil {
		return nil, errors.NewAppError("failed to commit transaction:", "", err)
	}

	result, err := s.transactionRepository.FindTransactionByID(ctx, transaction.ID)
	/**
	At this point, abortive error handling is redundant because transaction and ledger entries are already saved
	therefore the whole operation is complete. The only thing that can go wrong here is a failure to read
	from the db. It shouldn't send an error message to the client as that would be misleading
	*/
	if err != nil {
		logger.Error("failed to read the deposit transaction from the db", "error", err)
		return &DepositResponse{
			AccountID:       req.AccountID,
			Amount:          amount,
			CompletedAt:     &transaction.CreatedAt,
			Status:          models.TransactionStatusCompleted,
			TransactionID:   transaction.ID,
			TransactionType: transaction.TransactionType,
		}, nil
	}
	return &DepositResponse{
		AccountID:       req.AccountID,
		Amount:          amount,
		CompletedAt:     result.CompletedAt,
		Status:          result.Status,
		TransactionID:   result.ID,
		TransactionType: result.TransactionType,
	}, nil
}

func (s *ledgerService) GetAccountBalance(ctx context.Context, accountID uuid.UUID) (*AccountBalanceResponse, error) {
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	account, err := s.accountRepository.FindAccountByID(ctx, accountID)
	if err != nil {
		logger.Error("Failed to find account by ID", "error", err)
		return nil, err
	}

	if account.ID == models.SystemExternalAccountID {
		logger.Error("Can not return system account balance to client")
		return nil, errors.NewInvalidRequestError("Invalid account ID", nil)
	}

	balance, err := s.ledgerEntryRepository.GetAccountBalance(ctx, accountID)
	if err != nil {
		logger.Error("Failed to get account balance", "error", err)
		return nil, err
	}

	return &AccountBalanceResponse{
		AccountID: accountID,
		Balance:   balance.String(),
	}, nil
}

func (s *ledgerService) GetTransactionHistory(ctx context.Context, req *TransactionHistoryRequest) (*TransactionHistoryResponse, error) {
	/**
	1. find all transactions with this account ID
	2. return the ledger entries for each transaction
	*/
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	transactions, err := s.transactionRepository.FindTransactionsByAccountID(ctx, req.AccountID)
	if err != nil {
		logger.Error("Failed to get transactions", "error", err)
		return nil, err
	}

	return &TransactionHistoryResponse{
		Transactions: *transactions,
	}, nil
}

func (s *ledgerService) Transfer(ctx context.Context, req *TransferRequest) (*TransferResponse, error) {
	/**
	1. validate amount is not negative
	2. validate sender and receiver accounts are different
	3. proceed if there is no transaction with the idempotency key
	4. verify both accounts exist
	5. begin db transaction
	6. get the account balance of the sender's account
	7. if the sender's account is insufficient, rollback
	8. save a transaction to the db
	9. if saving the transaction fails because of a used idempotency key, return
	10. create a ledger entry that debits the sender account
	11. create a ledger entry that credits the receiver account
	12. save ledger entries to the db
	13. mark transaction as complete
	14. commit transaction
	*/
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	amount := decimal.NewFromFloat(req.Amount)

	if amount.LessThanOrEqual(decimal.Zero) {
		logger.Error("Failed to transfer. Amount less than or equal to zero", "amount", req.Amount, "decimalAmount", amount.String())
		return nil, errors.NewInvalidRequestError("Transfer amount is less than or equal to zero", nil)
	}

	if req.FromAccountID == req.ToAccountID {
		logger.Error("Failed to transfer. FromAccountID can not be the same as ToAccountID")
		return nil, errors.NewInvalidRequestError("FromAccountID is the same as ToAccountID", nil)
	}

	if req.FromAccountID == models.SystemExternalAccountID {
		logger.Error("Failed to transfer. Invalid FromAccountID")
		return nil, errors.NewInvalidRequestError("Invalid FromAccountID", nil)
	}

	if req.ToAccountID == models.SystemExternalAccountID {
		logger.Error("Failed to transfer. Invalid ToAccountID")
		return nil, errors.NewInvalidRequestError("Invalid ToAccountID", nil)
	}

	_, err := s.transactionRepository.FindTransactionByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		logger.Error("Transaction with idempotency key already exists", "idempotency_key", req.IdempotencyKey)
		return nil, errors.NewInvalidRequestError("Transaction with idempotency key already exists", nil)
	}
	if errors.GetErrorType(err) != errors.ErrorTypeNotFound {
		logger.Error("Failed to find transaction by idempotency key", "error", err.Error())
		return nil, errors.NewDatabaseError(err.Error(), err)
	}

	_, err = s.accountRepository.FindAccountByID(ctx, req.FromAccountID)
	if err != nil {
		logger.Error("Failed to find sender account")
		return nil, errors.NewInvalidRequestError("invalid sender account id", err)
	}
	_, err = s.accountRepository.FindAccountByID(ctx, req.ToAccountID)
	if err != nil {
		logger.Error("Failed to find receiver account")
		return nil, errors.NewInvalidRequestError("invalid receiver account id", err)
	}

	// I am passing false here because the
	dbTrx := s.transactionRepository.BeginTrx(ctx, false)
	defer func() {
		if r := recover(); r != nil {
			dbTrx.Rollback()
			panic(r)
		}
	}()

	balance, err := s.ledgerEntryRepository.GetAccountBalanceInTX(ctx, dbTrx, req.FromAccountID)
	if err != nil {
		logger.Error("Failed to get account balance", "error", err)
		dbTrx.Rollback()
		return nil, errors.NewInternalServerError("Failed to get balance", nil)
	}

	if balance.LessThan(amount) {
		logger.Error("Failed to perform transfer. Insufficient balance")
		dbTrx.Rollback()
		return nil, errors.NewForbiddenError("Insufficient sender balance", nil)
	}

	metadata := models.TransactionMetadata{
		"amount":          amount.String(),
		"from_account_id": req.FromAccountID,
		"to_account_id":   req.ToAccountID,
	}

	transaction, err := s.transactionRepository.CreateTransactionInTX(ctx, dbTrx, &models.Transaction{
		IdempotencyKey:  req.IdempotencyKey,
		TransactionType: models.TransactionTypeTransfer,
		Status:          models.TransactionStatusPending,
		Metadata:        metadata,
	})

	if err != nil {
		dbTrx.Rollback()
		if errors.GetErrorType(err) == errors.ErrorTypeConflict {
			logger.Error("Failed to create transaction. Idempotency key already exists", "error", err)
			return nil, err
		}
		return nil, err
	}

	entries := []models.LedgerEntry{
		{
			TransactionID: transaction.ID,
			AccountID:     req.FromAccountID,
			EntryType:     models.LedgerEntryTypeDebit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
		{
			TransactionID: transaction.ID,
			AccountID:     req.ToAccountID,
			EntryType:     models.LedgerEntryTypeCredit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
	}

	if err := s.ledgerEntryRepository.CreateLedgerEntries(ctx, dbTrx, &entries); err != nil {
		dbTrx.Rollback()
		logger.Error("Failed to create ledger entries", "error", err)
		return nil, errors.NewAppError("Failed to create ledger entries", "", err)
	}

	// Mark transaction as completed
	if err := s.transactionRepository.CompleteTransaction(ctx, dbTrx, transaction.ID); err != nil {
		dbTrx.Rollback()
		logger.Error("Failed to mark transaction as completed", "error", err)
		return nil, errors.NewAppError("Failed to complete transaction", "", err)
	}

	if err := dbTrx.Commit().Error; err != nil {
		logger.Error("middle eastern")
		return nil, errors.NewDatabaseError("failed to commit transaction", err)
	}

	return &TransferResponse{
		Amount:        amount.String(),
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		TransactionID: transaction.ID,
	}, nil
}

func (s *ledgerService) Withdraw(ctx context.Context, req *WithdrawalRequest) (*WithdrawalResponse, error) {
	/**
	1. validate amount is not less than zero
	2. check for existing transaction with this idempotency key
	3. proceed if there is no transaction with that idempotency key
	4. verify that the account exists
	5. begin db transaction
	6. check the account balance as part of the db transaction
	7. if the balance is insufficient, return an insuffient balance error and rollback the db transaction
	8. commit the db transaction
	9. save a transaction to the db
	10. if saving the transaction fails due to an idempotency conflict return
	11. check the balance again as part of the db transaction
	12. if balance is insufficient, rollback
	13. create ledger entries
	14. save ledger entries to the db
	15. mark the transaction as completed
	16. commit transaction
	17. return
	*/
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	amount := decimal.NewFromFloat(req.Amount)

	if amount.LessThanOrEqual(decimal.Zero) {
		logger.Error("Withdrawal amount is less than or equal to zero")
		return nil, errors.NewInvalidRequestError("Invalid withdrawal amount", nil)
	}

	_, err := s.transactionRepository.FindTransactionByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		logger.Error("Transaction with idempotency key already exists", "idempotency_key", req.IdempotencyKey)
		return nil, errors.NewInvalidRequestError("Transaction with idempotency key already exists", nil)
	}
	if errors.GetErrorType(err) != errors.ErrorTypeNotFound {
		logger.Error("Failed to find transaction by idempotency key", "error", err.Error())
		return nil, errors.NewDatabaseError(err.Error(), err)
	}

	_, err = s.accountRepository.FindAccountByID(ctx, req.AccountID)
	if err != nil {
		logger.Error("Failed to find account")
		return nil, errors.NewInvalidRequestError("invalid account id", err)
	}

	dbTrx := s.transactionRepository.BeginTrx(ctx, false)
	defer func() {
		if r := recover(); r != nil {
			dbTrx.Rollback()
			panic(r)
		}
	}()

	balance, err := s.ledgerEntryRepository.GetAccountBalanceInTX(ctx, dbTrx, req.AccountID)
	if err != nil {
		logger.Error("Failed to get account balance", "error", err)
		return nil, err
	}

	if balance.LessThan(amount) {
		logger.Error("Insufficient account balance")
		return nil, errors.NewForbiddenError("Insufficient account balance", nil)
	}

	metadata := models.TransactionMetadata{
		"amount":     amount.String(),
		"account_id": req.AccountID,
	}

	transaction, err := s.transactionRepository.CreateTransactionInTX(ctx, dbTrx, &models.Transaction{
		IdempotencyKey:  req.IdempotencyKey,
		TransactionType: models.TransactionTypeWithdrawal,
		Status:          models.TransactionStatusPending,
		Metadata:        metadata,
	})

	if err != nil {
		dbTrx.Rollback()
		if errors.GetErrorType(err) == errors.ErrorTypeConflict {
			logger.Error("Failed to create transaction. Idempotency key already exists", "error", err)
			return nil, err
		}
		logger.Error("Failed to create transaction", "error", err)
		return nil, err
	}

	entries := []models.LedgerEntry{
		{
			TransactionID: transaction.ID,
			AccountID:     req.AccountID,
			EntryType:     models.LedgerEntryTypeDebit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
		{
			TransactionID: transaction.ID,
			AccountID:     models.SystemExternalAccountID,
			EntryType:     models.LedgerEntryTypeCredit,
			Amount:        models.DecimalValue{Decimal: amount},
		},
	}

	if err := s.ledgerEntryRepository.CreateLedgerEntries(ctx, dbTrx, &entries); err != nil {
		dbTrx.Rollback()
		logger.Error("Failed to create ledger entries", "error", err)
		return nil, err
	}

	if err := s.transactionRepository.CompleteTransaction(ctx, dbTrx, transaction.ID); err != nil {
		dbTrx.Rollback()
		logger.Error("Failed to mark transaction as completed", "error", err)
		return nil, err
	}

	if err := dbTrx.Commit().Error; err != nil {
		logger.Error("Failed to commit transaction", "error", err)
		return nil, err
	}

	result, err := s.transactionRepository.FindTransactionByID(ctx, transaction.ID)
	if err != nil {
		logger.Error("failed to read the deposit transaction from the db", "error", err)
		return &WithdrawalResponse{
			AccountID:   req.AccountID,
			Amount:      amount.String(),
			CompletedAt: time.Now(),
			Status:      models.TransactionStatusCompleted,
		}, nil
	}

	return &WithdrawalResponse{
		AccountID:   req.AccountID,
		Amount:      amount.String(),
		Status:      result.Status,
		CompletedAt: *result.CompletedAt,
	}, nil
}
