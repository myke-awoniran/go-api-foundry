package domain

import (
	"github.com/akeren/go-api-foundry/config"
	"github.com/akeren/go-api-foundry/domain/accounts"
	"github.com/akeren/go-api-foundry/domain/ledger"
	"github.com/akeren/go-api-foundry/domain/monitoring"
	"github.com/akeren/go-api-foundry/domain/waitlist"
)

func SetupCoreDomain(appConfig *config.ApplicationConfig) {
	// Use factory to create controllers
	accountsFactory := accounts.NewAccountServiceFactory(appConfig.DB, appConfig.Logger)
	appConfig.RouterService.MountController(accountsFactory.CreateController())
	monitoringFactory := monitoring.NewMonitoringControllerFactory(appConfig.DB, appConfig.Logger, appConfig.Cache)
	appConfig.RouterService.MountController(monitoringFactory.CreateController())
	ledgerFactory := ledger.NewLedgerServiceFactory(appConfig.DB, appConfig.Logger)
	appConfig.RouterService.MountController(ledgerFactory.CreateController())
	waitlistFactory := waitlist.NewWaitlistServiceFactory(appConfig.DB, appConfig.Logger)
	appConfig.RouterService.MountController(waitlistFactory.CreateController())
}
