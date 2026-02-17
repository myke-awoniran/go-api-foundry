package ledger

import (
	"context"
	"strconv"

	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/internal/log"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"gorm.io/gorm"
)

func NewLedgerController(db *gorm.DB, logger *log.Logger) *router.RESTController {
	return router.NewVersionedRESTController(
		"LedgerController",
		"v1",
		"/ledger",
		func(rs *router.RouterService, c *router.RESTController) {
			repo := NewLedgerRepository(db)
			svc := NewLedgerService(logger, db, repo)

			// Ensure system accounts exist.
			if err := svc.Init(context.Background()); err != nil {
				logger.Error("ledger init failed", "error", err)
			}

			rs.AddPostHandler(c, nil, "/accounts", createAccountHandler(svc))
			rs.AddGetHandler(c, nil, "/accounts/:id/balance", getBalanceHandler(svc))
			rs.AddGetHandler(c, nil, "/accounts/:id/transactions", listAccountTransactionsHandler(svc))
			rs.AddPostHandler(c, nil, "/deposits", depositHandler(svc))
			rs.AddPostHandler(c, nil, "/withdrawals", withdrawHandler(svc))
			rs.AddPostHandler(c, nil, "/transfers", transferHandler(svc))
			rs.AddGetHandler(c, nil, "/transactions/:id", getTransactionHandler(svc))
		},
	)
}

func createAccountHandler(svc LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)
		var req CreateAccountRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			logger.Error("Failed to bind request", "error", err)
			validationErrors := apperrors.FormatValidationErrors(err, &req)
			if len(validationErrors) > 0 {
				return router.BadRequestResult("Invalid request payload", validationErrors)
			}
			return router.BadRequestResult("Invalid request body", nil)
		}
		resp, err := svc.CreateAccount(ctx.Request.Context(), &req)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.CreatedResult(resp, "Account")
	}
}

func getBalanceHandler(svc LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		id := ctx.Param("id")
		currency := ctx.Query("currency")
		resp, err := svc.GetBalance(ctx.Request.Context(), id, currency)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.OKResult(resp, "Balance retrieved successfully")
	}
}

func listAccountTransactionsHandler(svc LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		id := ctx.Param("id")
		limit, _ := strconv.Atoi(ctx.Query("limit"))
		offset, _ := strconv.Atoi(ctx.Query("offset"))
		resp, err := svc.ListAccountTransactions(ctx.Request.Context(), id, limit, offset)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.OKResult(resp, "Transactions retrieved successfully")
	}
}

func depositHandler(svc LedgerService) router.HandlerFunction {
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
		idem := ctx.GetHeader("Idempotency-Key")
		resp, err := svc.Deposit(ctx.Request.Context(), idem, &req)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.CreatedResult(resp, "Deposit")
	}
}

func withdrawHandler(svc LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)
		var req WithdrawRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			logger.Error("Failed to bind request", "error", err)
			validationErrors := apperrors.FormatValidationErrors(err, &req)
			if len(validationErrors) > 0 {
				return router.BadRequestResult("Invalid request payload", validationErrors)
			}
			return router.BadRequestResult("Invalid request body", nil)
		}
		idem := ctx.GetHeader("Idempotency-Key")
		resp, err := svc.Withdraw(ctx.Request.Context(), idem, &req)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.CreatedResult(resp, "Withdrawal")
	}
}

func transferHandler(svc LedgerService) router.HandlerFunction {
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
		idem := ctx.GetHeader("Idempotency-Key")
		resp, err := svc.Transfer(ctx.Request.Context(), idem, &req)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.CreatedResult(resp, "Transfer")
	}
}

func getTransactionHandler(svc LedgerService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		id := ctx.Param("id")
		resp, err := svc.GetTransaction(ctx.Request.Context(), id)
		if err != nil {
			return router.ErrorResult(apperrors.HTTPStatusCode(err), apperrors.GetHumanReadableMessage(err), nil)
		}
		return router.OKResult(resp, "Transaction retrieved successfully")
	}
}
