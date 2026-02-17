package ledger

import (
	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/internal/log"
	"gorm.io/gorm"
)

func NewLedgerController(
	db *gorm.DB,
	logger *log.Logger,
) *router.RESTController {
	return router.NewVersionedRESTController(
		"LedgerController",
		"v1",
		"/ledger",
		func(rs *router.RouterService, c *router.RESTController) {
			accountRepo := accounts.NewAccountRepository(db)
			ledgerEntryRepo := NewLedgerEntryRepository(db)
			transactionRepo := NewTransactionRepository(db)

			service := NewLedgerService(logger, accountRepo, ledgerEntryRepo, transactionRepo)

			rs.AddPatchHandler(c, nil, "/deposit", depositFundsHandler(service))
			rs.AddPatchHandler(c, nil, "/withdraw", withdrawFundsHandler(service))
			rs.AddPatchHandler(c, nil, "/transfer", transferFundsHandler(service))
		},
	)
}

func depositFundsHandler(service LedgerService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func transferFundsHandler(service LedgerService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func withdrawFundsHandler(service LedgerService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}
