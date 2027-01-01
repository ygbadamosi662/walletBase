package wallet

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ WalletStore = (*WalletRepository)(nil)

// WalletRepository dispatches WalletStore calls to the active storage driver.
type WalletRepository struct {
	driver *storage.Driver
}

// NewWalletRepository creates a new WalletRepository.
func NewWalletRepository(driver *storage.Driver) (*WalletRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &WalletRepository{driver: driver}, nil
}

func (r *WalletRepository) Save(ctx context.Context, dto SaveWalletDTO) (*models.Wallet, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *WalletRepository) FindByID(ctx context.Context, id string) (*models.Wallet, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *WalletRepository) FindByOwner(ctx context.Context, domainID string, ownerType models.WalletOwnerType, ownerID string) (*models.Wallet, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByOwnerPostgres(ctx, domainID, ownerType, ownerID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByOwner")
	}
}

func (r *WalletRepository) LockForUpdate(ctx context.Context, id string) (*models.Wallet, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.lockForUpdatePostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "LockForUpdate")
	}
}

func (r *WalletRepository) FindByFilter(ctx context.Context, filter WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *WalletRepository) Update(context.Context, SaveWalletDTO) error {
	return fmt.Errorf("wallet ownership and domain are immutable")
}

func (r *WalletRepository) UpdateStatus(ctx context.Context, id string, status models.WalletStatus) (*models.Wallet, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateStatusPostgres(ctx, id, status)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateStatus")
	}
}

func (r *WalletRepository) Delete(ctx context.Context, id string) error {
	_, err := r.UpdateStatus(ctx, id, models.WalletStatusClosed)
	return err
}

func (r *WalletRepository) GetWalletBalance(ctx context.Context, walletID string) (decimal.Decimal, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getWalletBalancePostgres(ctx, walletID)
	default:
		return decimal.Zero, storage.NewUnsupportedDriverError(r.driver.Active, "GetWalletBalance")
	}
}

func (r *WalletRepository) GetDomainAggregateBalance(ctx context.Context, domainID string) (decimal.Decimal, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getDomainAggregateBalancePostgres(ctx, domainID)
	default:
		return decimal.Zero, storage.NewUnsupportedDriverError(r.driver.Active, "GetDomainAggregateBalance")
	}
}
