package barter_exchange

import (
	"context"
	"fmt"
	"time"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ BarterExchangeStore = (*BarterExchangeRepository)(nil)

// BarterExchangeRepository dispatches BarterExchangeStore calls to the active storage driver.
type BarterExchangeRepository struct {
	driver *storage.Driver
}

// NewBarterExchangeRepository creates a new BarterExchangeRepository.
func NewBarterExchangeRepository(driver *storage.Driver) (*BarterExchangeRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &BarterExchangeRepository{driver: driver}, nil
}

func (r *BarterExchangeRepository) Save(ctx context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveExchangePostgres(ctx, ex)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *BarterExchangeRepository) FindByID(ctx context.Context, id string) (*models.BarterExchange, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findExchangeByIDPostgres(ctx, id, false)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *BarterExchangeRepository) LockForUpdate(ctx context.Context, id string) (*models.BarterExchange, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findExchangeByIDPostgres(ctx, id, true)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "LockForUpdate")
	}
}

func (r *BarterExchangeRepository) FindByFilter(ctx context.Context, filter ExchangeFilter) (*repositories.PaginationDTO[*models.BarterExchange], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findExchangesByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *BarterExchangeRepository) Update(ctx context.Context, ex *models.BarterExchange) error {
	_, err := r.UpdateExchange(ctx, ex)
	return err
}

func (r *BarterExchangeRepository) Delete(context.Context, string) error {
	return fmt.Errorf("barter exchanges cannot be deleted")
}

func (r *BarterExchangeRepository) UpdateExchange(ctx context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateExchangePostgres(ctx, ex)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateExchange")
	}
}

func (r *BarterExchangeRepository) ListDueAutoCallIns(ctx context.Context, now time.Time, limit int) ([]*models.BarterExchange, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listDueAutoCallInsPostgres(ctx, now, limit)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListDueAutoCallIns")
	}
}

func (r *BarterExchangeRepository) SaveLock(ctx context.Context, lock *models.WalletBalanceLock) (*models.WalletBalanceLock, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveLockPostgres(ctx, lock)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveLock")
	}
}

func (r *BarterExchangeRepository) FindLockByExchangeID(ctx context.Context, exchangeID string) (*models.WalletBalanceLock, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findLockByExchangeIDPostgres(ctx, exchangeID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindLockByExchangeID")
	}
}

func (r *BarterExchangeRepository) UpdateLockStatus(ctx context.Context, lockID string, status models.BalanceLockStatus) (*models.WalletBalanceLock, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateLockStatusPostgres(ctx, lockID, status)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateLockStatus")
	}
}

func (r *BarterExchangeRepository) SaveReservation(ctx context.Context, res *models.BarterReservation) (*models.BarterReservation, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveReservationPostgres(ctx, res)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveReservation")
	}
}

func (r *BarterExchangeRepository) ListReservationsByExchange(ctx context.Context, exchangeID string) ([]models.BarterReservation, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listReservationsByExchangePostgres(ctx, exchangeID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListReservationsByExchange")
	}
}

func (r *BarterExchangeRepository) SaveObligation(ctx context.Context, ob *models.BarterObligation) (*models.BarterObligation, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveObligationPostgres(ctx, ob)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveObligation")
	}
}

func (r *BarterExchangeRepository) ListObligationsByExchange(ctx context.Context, exchangeID string) ([]models.BarterObligation, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listObligationsByExchangePostgres(ctx, exchangeID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListObligationsByExchange")
	}
}

func (r *BarterExchangeRepository) UpdateObligationOutcome(ctx context.Context, id string, status models.ObligationOutcomeStatus, failureReason string, positionID *string) (*models.BarterObligation, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateObligationOutcomePostgres(ctx, id, status, failureReason, positionID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateObligationOutcome")
	}
}

func (r *BarterExchangeRepository) SaveCallInAttempt(ctx context.Context, att *models.BarterCallInAttempt) (*models.BarterCallInAttempt, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveCallInAttemptPostgres(ctx, att)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveCallInAttempt")
	}
}

func (r *BarterExchangeRepository) ListCallInAttempts(ctx context.Context, exchangeID string) ([]models.BarterCallInAttempt, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listCallInAttemptsPostgres(ctx, exchangeID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListCallInAttempts")
	}
}

func (r *BarterExchangeRepository) GetPlatformDefaults(ctx context.Context) (*models.BarterPlatformDefaults, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getPlatformDefaultsPostgres(ctx)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "GetPlatformDefaults")
	}
}

func (r *BarterExchangeRepository) UpdatePlatformDefaults(ctx context.Context, def *models.BarterPlatformDefaults) (*models.BarterPlatformDefaults, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updatePlatformDefaultsPostgres(ctx, def)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdatePlatformDefaults")
	}
}

func (r *BarterExchangeRepository) UpsertWalletBalancingConfig(ctx context.Context, cfg *models.BarterWalletBalancingConfig) (*models.BarterWalletBalancingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.upsertWalletBalancingConfigPostgres(ctx, cfg)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpsertWalletBalancingConfig")
	}
}

func (r *BarterExchangeRepository) FindWalletBalancingConfig(ctx context.Context, integrationID, domainID string) (*models.BarterWalletBalancingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findWalletBalancingConfigPostgres(ctx, integrationID, domainID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindWalletBalancingConfig")
	}
}

func (r *BarterExchangeRepository) UpsertPositionPurchasingConfig(ctx context.Context, cfg *models.BarterPositionPurchasingConfig) (*models.BarterPositionPurchasingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.upsertPositionPurchasingConfigPostgres(ctx, cfg)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpsertPositionPurchasingConfig")
	}
}

func (r *BarterExchangeRepository) FindPositionPurchasingConfig(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.BarterPositionPurchasingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findPositionPurchasingConfigPostgres(ctx, integrationID, purchasingDomainID, sellingDomainID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindPositionPurchasingConfig")
	}
}

func (r *BarterExchangeRepository) UpsertAutoCallInConfig(ctx context.Context, cfg *models.BarterAutoCallInConfig) (*models.BarterAutoCallInConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.upsertAutoCallInConfigPostgres(ctx, cfg)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpsertAutoCallInConfig")
	}
}

func (r *BarterExchangeRepository) FindAutoCallInConfig(ctx context.Context, integrationID, domainID string) (*models.BarterAutoCallInConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findAutoCallInConfigPostgres(ctx, integrationID, domainID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindAutoCallInConfig")
	}
}
