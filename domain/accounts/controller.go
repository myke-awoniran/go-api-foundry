package accounts

import (
	"time"

	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/internal/log"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/akeren/go-api-foundry/pkg/ratelimit"
	"gorm.io/gorm"
)

func NewAccountController(
	db *gorm.DB,
	logger *log.Logger,
) *router.RESTController {
	return router.NewVersionedRESTController(
		"AccountController",
		"v1",
		"/accounts",
		func(rs *router.RouterService, c *router.RESTController) {
			repository := NewAccountRepository(db)
			service := NewAccountService(logger, repository)

			accountCreationLimiter := createAccountCreationLimiter()

			rs.AddPostHandler(c, accountCreationLimiter, "", createAccountHandler(service))
			rs.AddGetHandler(c, nil, "", getAccountsHandler(service))
			rs.AddGetHandler(c, nil, "/:uuid", getAccountHandler(service))
			rs.AddGetHandler(c, nil, "/:uuid/balance", getBalanceHandler(service))
		},
	)
}

func createAccountCreationLimiter() ratelimit.RateLimiter {
	const accountCreationRequestsPerMinute = 30

	config := &ratelimit.RateLimitConfig{
		Requests: accountCreationRequestsPerMinute,
		Window:   time.Minute,
		Redis:    nil,
		Logger:   nil,
	}
	return ratelimit.NewRateLimiter(config)
}

func createAccountHandler(service AccountService) router.HandlerFunction {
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

		response, err := service.CreateAccount(ctx.Request.Context(), &req)
		if err != nil {
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}
		return router.CreatedResult(response, "account created")
	}
}

func getAccountHandler(service AccountService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		accountUUID, errResult := router.ParseUUIDParam(ctx, "uuid")
		if errResult != nil {
			return errResult
		}

		account, err := service.GetAccount(ctx.Request.Context(), accountUUID)
		if err != nil {
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}

		return router.OKResult(account, "account fetched")
	}
}

func getAccountsHandler(service AccountService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		logger := router.GetLogger(ctx)

		accounts, err := service.GetAccounts(ctx.Request.Context())
		if err != nil {
			logger.Error("Failed to get accounts", "error", err)
			return router.ErrorResult(
				apperrors.HTTPStatusCode(err),
				apperrors.GetHumanReadableMessage(err),
				nil,
			)
		}

		return router.OKResult(accounts, "accounts fetched")
	}
}

func getBalanceHandler(service AccountService) router.HandlerFunction {
	return func(ctx *router.RequestContext) *router.ServiceResult {
		return router.OKResult(map[string]string{}, "account balance fetched")
	}
}
