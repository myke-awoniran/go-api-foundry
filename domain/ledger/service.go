package ledger

import (
	"context"

	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/internal/log"
	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
)

type LedgerService interface {
	Deposit(ctx context.Context, req *DepositRequest) (*DepositResponse, error)
	GetTransactionHistory(ctx context.Context, accountUUID uuid.UUID) (*TransactionHistoryResponse, error)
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

	if req.Amount <= 0 {
		return nil, errors.NewInvalidRequestError("Invalid deposit amount", nil)
	}

	_, err := s.transactionRepository.FindTransactionByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		logger.Error("Deposit with idempotency key already exists", "idempotency_key", req.IdempotencyKey)
		return nil, errors.NewInvalidRequestError("Deposit with idempotency key already exists", nil)
	}
	if errors.GetErrorType(err) != errors.ErrorTypeNotFound {
		logger.Error("Failed to find transaction by idempotency key", "error", err.Error())
		return nil, errors.NewDatabaseError(err.Error(), err)
	}

	_, err = s.accountRepository.FindAccountByUUID(ctx, req.AccountUUID)
	if err != nil {
		logger.Error("Account does not exist")
		return nil, errors.NewInvalidRequestError("invalid account uuid", err)
	}

	metadata := map[string]any{
		"account_uuid": req.AccountUUID,
		"amount":       req.Amount,
	}
	transaction, err := s.transactionRepository.CreateTransaction(ctx, &models.Transaction{
		IdempotencyKey:  req.IdempotencyKey,
		TransactionType: models.TransactionTypeDeposit,
		Status:          models.TransactionStatusPending,
		Metadata:        metadata,
	})
	if err != nil {
		return nil, err
	}

	dbTrx := s.ledgerEntryRepository.BeginTrx(ctx)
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
			Amount:        req.Amount,
		},
		{
			TransactionID: transaction.ID,
			AccountID:     req.AccountUUID,
			EntryType:     models.LedgerEntryTypeCredit,
			Amount:        req.Amount,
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

	// Fetch updated transaction
	// return s.transactionRepository.FindTransactionByUUID(ctx, tx.ID)
	return nil, nil
}

func (s *ledgerService) GetTransactionHistory(ctx context.Context, accountUUID uuid.UUID) (*TransactionHistoryResponse, error) {
	/**
	1. find all transactions related to this account UUID
	2. return the ledger entries for each transaction
	*/
	return nil, nil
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
	return nil, nil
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
	return nil, nil
}
