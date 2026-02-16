package accounts

import (
	"context"

	"github.com/akeren/go-api-foundry/internal/log"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
)

type AccountService interface {
	CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error)
}

type accountService struct {
	logger     *log.Logger
	repository AccountRepository
}

func NewAccountService(logger *log.Logger, repository AccountRepository) AccountService {
	return &accountService{logger: logger, repository: repository}
}

func (s *accountService) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error) {
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	if req == nil {
		logger.Error("Create Account received empty request")
		return nil, apperrors.NewInvalidRequestError("request can not be nil", nil)
	}

	return nil, nil
}
