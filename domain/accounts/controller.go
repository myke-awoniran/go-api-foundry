package accounts

import (
	"time"

	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/internal/log"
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
			rs.AddGetHandler(c, nil, "/:num/balance", getBalanceHandler(service))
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
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func depositFundsHandler(service AccountService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func withdrawFundsHandler(service AccountService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func createTransferHandler(service AccountService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}

func getBalanceHandler(service AccountService) router.HandlerFunction {
	return func(rc *router.RequestContext) *router.ServiceResult {
		return nil
	}
}
