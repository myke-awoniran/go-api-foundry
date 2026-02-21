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
			rs.AddGetHandler(c, nil, "/balance/:account_id", getAccountBalanceHandler(service))
			rs.AddGetHandler(c, nil, "/history/:account_id", getTransactionHistoryHandler(service))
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
		return router.OKResult(response, "Deposit completed")
	}
}

func getAccountBalanceHandler(service LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		accountID, errResult := router.ParseUUIDParam(ctx, "account_id")
		if errResult != nil {
			logger.Error("Failed to parse uuid param", "error", errResult.Message)
			return errResult
		}

		response, err := service.GetAccountBalance(ctx.Request.Context(), accountID)
		if err != nil {
			logger.Error("Failed to get acount balance", "error", err)
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.OKResult(response, "Account balance fetched")
	}
}

func getTransactionHistoryHandler(service LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		accountID, errResult := router.ParseUUIDParam(ctx, "account_id")
		if errResult != nil {
			logger.Error("Invalid account_id param", "error", errResult.Message)
			return errResult
		}

		limit, errResult := router.ParseIntQuery(ctx, "limit")
		if errResult != nil {
			limit = 20
		}

		offset, errResult := router.ParseIntQuery(ctx, "offset")
		if errResult != nil {
			offset = 0
		}

		req := TransactionHistoryRequest{
			AccountID: accountID,
			Limit:     limit,
			Offset:    offset,
		}

		history, err := service.GetTransactionHistory(ctx.Request.Context(), &req)
		if err != nil {
			logger.Error("Failed to get transaction history")
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.OKResult(history, "Fetched transaction history")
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
