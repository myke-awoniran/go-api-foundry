package ledger

import (
	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/internal/log"
	"gorm.io/gorm"
)

type LedgerControllerFactory interface {
	CreateController() *router.RESTController
}

type ledgerControllerFactory struct {
	db     *gorm.DB
	logger *log.Logger
}

func NewLedgerControllerFactory(db *gorm.DB, logger *log.Logger) LedgerControllerFactory {
	return &ledgerControllerFactory{db: db, logger: logger}
}

func (f *ledgerControllerFactory) CreateController() *router.RESTController {
	return NewLedgerController(f.db, f.logger)
}
