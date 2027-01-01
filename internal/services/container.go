package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"wallet-base/internal/config"
	"wallet-base/internal/providers"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/barter_exchange"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/creator"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/localization"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
	auditrepo "wallet-base/internal/storage/repositories/audit_event"
	barterrepo "wallet-base/internal/storage/repositories/barter_exchange"
	convrepo "wallet-base/internal/storage/repositories/conversion"
	creatorrepo "wallet-base/internal/storage/repositories/creator"
	credrepo "wallet-base/internal/storage/repositories/creator_credential"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	locrepo "wallet-base/internal/storage/repositories/localization"
	posrepo "wallet-base/internal/storage/repositories/position"
	userepo "wallet-base/internal/storage/repositories/usage"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// Container wires all domain services and configuration.
type Container struct {
	Config           config.Config
	ProviderRegistry *providers.ProviderRegistry
	Audit            *audit.Service
	Creator          *creator.Service
	ValueUnit        *value_unit.Service
	CustomValue      *custom_value.Service
	Domain           *domain.Service
	Wallet           *wallet.Service
	Position         *position.Service
	Usage            *usage.Service
	Conversion       *conversion.Service
	Localization     *localization.Service
	BarterExchange   *barter_exchange.Service

	workerCtx    context.Context
	workerCancel context.CancelFunc
	workerWG     sync.WaitGroup
}

// Shutdown cancels all background workers owned by the container and waits for them to exit.
func (c *Container) Shutdown() {
	if c == nil {
		return
	}
	if c.workerCancel != nil {
		c.workerCancel()
	}
	c.workerWG.Wait()
}

// NewContainer initializes repositories and domain services from the active storage driver and config.
func NewContainer(_ context.Context, driver *storage.Driver, cfg config.Config) (*Container, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is not initialized")
	}

	txMgr, err := repositories.NewTxManager(driver)
	if err != nil {
		return nil, fmt.Errorf("init tx manager: %w", err)
	}
	audits, err := auditrepo.NewAuditEventRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init audit repository: %w", err)
	}
	creators, err := creatorrepo.NewCreatorRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init creator repository: %w", err)
	}
	creds, err := credrepo.NewCreatorCredentialRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init creator credential repository: %w", err)
	}
	valueUnits, err := vurepo.NewValueUnitRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init value unit repository: %w", err)
	}
	customValues, err := cvrepo.NewCustomValueRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init custom value repository: %w", err)
	}
	domains, err := domrepo.NewDomainRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init domain repository: %w", err)
	}
	wallets, err := walletrepo.NewWalletRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init wallet repository: %w", err)
	}
	positions, err := posrepo.NewPositionRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init position repository: %w", err)
	}
	usages, err := userepo.NewUsageRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init usage repository: %w", err)
	}
	conversions, err := convrepo.NewConversionRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init conversion repository: %w", err)
	}
	localizations, err := locrepo.NewLocalizationRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init localization repository: %w", err)
	}
	barters, err := barterrepo.NewBarterExchangeRepository(driver)
	if err != nil {
		return nil, fmt.Errorf("init barter exchange repository: %w", err)
	}

	registry := providers.NewProviderRegistry()
	registry.Register("open_er_api", providers.NewOpenERAPIProvider())
	registry.Register("frankfurter", providers.NewFrankfurterProvider())
	registry.Register("coingecko", providers.NewCoinGeckoProvider())

	auditSvc := audit.NewService(audits)
	creatorSvc := creator.NewService(creators, creds, txMgr, auditSvc)
	vuSvc := value_unit.NewService(valueUnits, txMgr, auditSvc)
	cvSvc := custom_value.NewService(customValues, valueUnits, domains, wallets, txMgr, auditSvc)
	domSvc := domain.NewService(domains, customValues, wallets, txMgr, auditSvc)
	walletSvc := wallet.NewService(wallets, domains, txMgr, auditSvc)
	walletSvc.SetAccountingStores(positions, usages)
	posSvc := position.NewService(positions, domains, customValues, wallets, txMgr, auditSvc)
	useSvc := usage.NewService(usages, domains, customValues, wallets, txMgr, auditSvc)
	convSvc := conversion.NewService(conversions, valueUnits, customValues, domains, registry, txMgr, auditSvc)
	locSvc := localization.NewService(localizations, domains, customValues, wallets, positions, txMgr, auditSvc)
	barterSvc := barter_exchange.NewService(barters, localizations, domains, customValues, wallets, usages, convSvc, locSvc, txMgr, auditSvc)

	workerCtx, workerCancel := context.WithCancel(context.Background())

	c := &Container{
		Config:           cfg,
		ProviderRegistry: registry,
		Audit:            auditSvc,
		Creator:          creatorSvc,
		ValueUnit:        vuSvc,
		CustomValue:      cvSvc,
		Domain:           domSvc,
		Wallet:           walletSvc,
		Position:         posSvc,
		Usage:            useSvc,
		Conversion:       convSvc,
		Localization:     locSvc,
		BarterExchange:   barterSvc,
		workerCtx:        workerCtx,
		workerCancel:     workerCancel,
	}

	c.workerWG.Add(1)
	go func() {
		defer c.workerWG.Done()
		if err := barterSvc.RunAutoCallInWorker(workerCtx, 5*time.Second, 50); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("[WORKERS] barter auto-call-in worker stopped: %v", err)
		}
	}()

	return c, nil
}
