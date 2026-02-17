package ledger

import (
	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/internal/log"
)

type LedgerService interface{}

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
