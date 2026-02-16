package accounts

import (
	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/internal/log"
	"gorm.io/gorm"
)

type AccountServiceFactory interface {
	CreateService() AccountService
	CreateController() *router.RESTController
}

type DefaultAccountServiceFactory struct {
	db     *gorm.DB
	logger *log.Logger
}

func NewAccountServiceFactory(db *gorm.DB, logger *log.Logger) AccountServiceFactory {
	return &DefaultAccountServiceFactory{
		db:     db,
		logger: logger,
	}
}

func (f *DefaultAccountServiceFactory) CreateService() AccountService {
	repository := NewAccountRepository(f.db)
	return NewAccountService(f.logger, repository)
}

func (f *DefaultAccountServiceFactory) CreateController() *router.RESTController {
	return NewAccountController(f.db, f.logger)
}
