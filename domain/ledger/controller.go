package ledger

import (
	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/internal/log"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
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
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		var req DepositRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			logger.Error("Failed to bind request", "error", err)

			validationErrors := apperrors.FormatValidationErrors(err, &req)
			if len(validationErrors) > 0 {
				return router.BadRequestResult("Invalid request payload", validationErrors)
			}

			return router.BadRequestResult("Invalid request body", nil)
		}

		response, err := service.Deposit(ctx.Request.Context(), &req)
		if err != nil {
			logger.Error("failed to deposit funds", "error", err)
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.OKResult(response, "deposit completed")
	}
}

func transferFundsHandler(service LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		var req TransferRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			logger.Error("Failed to bind request", "error", err)

			validationErrors := apperrors.FormatValidationErrors(err, &req)
			if len(validationErrors) > 0 {
				return router.BadRequestResult("Invalid request payload", validationErrors)
			}

			return router.BadRequestResult("Invalid request body", nil)
		}

		response, err := service.Transfer(ctx.Request.Context(), &req)
		if err != nil {
			logger.Error("failed to transfer funds", "error", err)
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.OKResult(response, "transfer completed")
	}
}

func withdrawFundsHandler(service LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		var req WithdrawalRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			logger.Error("Failed to bind request", "error", err)

			validationErrors := apperrors.FormatValidationErrors(err, &req)
			if len(validationErrors) > 0 {
				return router.BadRequestResult("Invalid request payload", validationErrors)
			}

			return router.BadRequestResult("Invalid request body", nil)
		}

		response, err := service.Withdraw(ctx.Request.Context(), &req)
		if err != nil {
			logger.Error("failed to withdraw funds", "error", err)
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.OKResult(response, "withdrawal completed")
	}
}
