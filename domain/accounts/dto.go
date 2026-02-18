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
	AccountUUID uuid.UUID
	AccountType models.AccountType
	Balance     float64
}

func ToAccountModel(req *CreateAccountRequest) *models.Account {
	if req == nil {
		return nil
	}
	return &models.Account{
		Balance: 0,
		Type:    req.AccountType,
	}
}

func ToAccountResponse(model *models.Account) *AccountResponse {
	return &AccountResponse{
		AccountUUID: model.AccountUUID,
		AccountType: model.Type,
		Balance:     model.Balance,
	}
}
