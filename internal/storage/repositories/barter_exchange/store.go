package barter_exchange

import (
	"context"
	"time"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// BarterExchangeStore defines persistence operations for BarterExchanges,
// Reservations, Obligations, Balance Locks, Call-In Attempts, and Configurations.
type BarterExchangeStore interface {
	repositories.BaseRepo[
		string,
		*models.BarterExchange,
		ExchangeFilter,
		*models.BarterExchange,
	]

	LockForUpdate(ctx context.Context, id string) (*models.BarterExchange, error)
	UpdateExchange(ctx context.Context, ex *models.BarterExchange) (*models.BarterExchange, error)
	ListDueAutoCallIns(ctx context.Context, now time.Time, limit int) ([]*models.BarterExchange, error)

	SaveLock(ctx context.Context, lock *models.WalletBalanceLock) (*models.WalletBalanceLock, error)
	FindLockByExchangeID(ctx context.Context, exchangeID string) (*models.WalletBalanceLock, error)
	UpdateLockStatus(ctx context.Context, lockID string, status models.BalanceLockStatus) (*models.WalletBalanceLock, error)

	SaveReservation(ctx context.Context, res *models.BarterReservation) (*models.BarterReservation, error)
	ListReservationsByExchange(ctx context.Context, exchangeID string) ([]models.BarterReservation, error)

	SaveObligation(ctx context.Context, ob *models.BarterObligation) (*models.BarterObligation, error)
	ListObligationsByExchange(ctx context.Context, exchangeID string) ([]models.BarterObligation, error)
	UpdateObligationOutcome(ctx context.Context, id string, status models.ObligationOutcomeStatus, failureReason string, positionID *string) (*models.BarterObligation, error)

	SaveCallInAttempt(ctx context.Context, att *models.BarterCallInAttempt) (*models.BarterCallInAttempt, error)
	ListCallInAttempts(ctx context.Context, exchangeID string) ([]models.BarterCallInAttempt, error)

	GetPlatformDefaults(ctx context.Context) (*models.BarterPlatformDefaults, error)
	UpdatePlatformDefaults(ctx context.Context, def *models.BarterPlatformDefaults) (*models.BarterPlatformDefaults, error)

	UpsertWalletBalancingConfig(ctx context.Context, cfg *models.BarterWalletBalancingConfig) (*models.BarterWalletBalancingConfig, error)
	FindWalletBalancingConfig(ctx context.Context, integrationID, domainID string) (*models.BarterWalletBalancingConfig, error)

	UpsertPositionPurchasingConfig(ctx context.Context, cfg *models.BarterPositionPurchasingConfig) (*models.BarterPositionPurchasingConfig, error)
	FindPositionPurchasingConfig(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.BarterPositionPurchasingConfig, error)

	UpsertAutoCallInConfig(ctx context.Context, cfg *models.BarterAutoCallInConfig) (*models.BarterAutoCallInConfig, error)
	FindAutoCallInConfig(ctx context.Context, integrationID, domainID string) (*models.BarterAutoCallInConfig, error)
}
