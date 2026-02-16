package accounts

import "github.com/akeren/go-api-foundry/internal/models"

type CreateAccountRequest struct {
	AccountType string `json:"account_type"`
}

type CreateAccountResponse struct {
	Account models.Account
}
