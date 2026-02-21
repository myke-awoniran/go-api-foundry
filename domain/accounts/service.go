package accounts

import (
	"context"
	"fmt"

	"github.com/akeren/go-api-foundry/internal/log"
	"github.com/akeren/go-api-foundry/internal/models"
	apperrors "github.com/akeren/go-api-foundry/pkg/errors"
	"github.com/google/uuid"
)

type AccountService interface {
	CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error)
	GetAccount(ctx context.Context, accountUUID uuid.UUID) (*AccountResponse, error)
	GetAccounts(ctx context.Context) (*[]AccountResponse, error)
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

	if req.AccountType != models.AccountTypeUser {
		logger.Error(fmt.Sprintf("Blocked attempt to create a %s account via the API", req.AccountType))
		return nil, apperrors.NewForbiddenError("Only user accounts can be created via API", nil)
	}

	accountModel := ToAccountModel(req)

	acc, err := s.repository.CreateAccount(ctx, accountModel)
	if err != nil {
		logger.Error("Failed to create account", "error", err)
		return nil, err
	}

	return &CreateAccountResponse{Account: *acc}, nil
}

func (s *accountService) GetAccount(ctx context.Context, accountUUID uuid.UUID) (*AccountResponse, error) {
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	if accountUUID == uuid.Nil {
		logger.Error("Nil uuid passed to GetAccount", "uuid", accountUUID)
		return nil, apperrors.NewInvalidRequestError("invalid account uuid", nil)
	}

	account, err := s.repository.FindAccountByID(ctx, accountUUID)
	if err != nil {
		logger.Error("Failed to find account by uuid", "uuid", accountUUID, "error", err)
		return nil, err
	}

	res := ToAccountResponse(account)
	return res, nil
}

func (s *accountService) GetAccounts(ctx context.Context) (*[]AccountResponse, error) {
	logger := log.GetLoggerInstanceFromContext(ctx, s.logger)

	accounts, err := s.repository.GetAllAccounts(ctx)
	if err != nil {
		logger.Error("Failed to get all accounts", "error", err)
		return nil, err
	}

	if len(*accounts) == 0 {
		logger.Debug("Accounts empty")
		return &[]AccountResponse{}, nil
	}

	var accountResponses []AccountResponse

	for _, acc := range *accounts {
		res := AccountResponse{
			AccountID:   acc.ID,
			AccountType: acc.Type,
		}
		accountResponses = append(accountResponses, res)
	}
	return &accountResponses, nil
}
