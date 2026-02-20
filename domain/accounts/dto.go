package accounts

import (
	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/google/uuid"
)

type CreateAccountRequest struct {
	AccountType models.AccountType `json:"account_type" binding:"required,lowercase,max=20"`
}

type CreateAccountResponse struct {
	Account models.Account
}

type AccountResponse struct {
	AccountID   uuid.UUID          `json:"account_id"`
	AccountType models.AccountType `json:"account_type"`
}

func ToAccountModel(req *CreateAccountRequest) *models.Account {
	if req == nil {
		return nil
	}
	return &models.Account{
		Type: req.AccountType,
	}
}

func ToAccountResponse(model *models.Account) *AccountResponse {
	return &AccountResponse{
		AccountID:   model.ID,
		AccountType: model.Type,
	}
}
