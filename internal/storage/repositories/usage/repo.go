package usage

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ UsageStore = (*UsageRepository)(nil)

// UsageRepository dispatches UsageStore calls to the active storage driver.
type UsageRepository struct {
	driver *storage.Driver
}

// NewUsageRepository creates a new UsageRepository.
func NewUsageRepository(driver *storage.Driver) (*UsageRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &UsageRepository{driver: driver}, nil
}

func (r *UsageRepository) Save(ctx context.Context, dto SaveUsageDTO) (*models.Usage, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *UsageRepository) FindByID(ctx context.Context, id string) (*models.Usage, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *UsageRepository) FindByFilter(ctx context.Context, filter UsageFilter) (*repositories.PaginationDTO[*models.Usage], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *UsageRepository) Update(context.Context, SaveUsageDTO) error {
	return fmt.Errorf("usages are immutable")
}

func (r *UsageRepository) Delete(context.Context, string) error {
	return fmt.Errorf("usages are immutable")
}

func (r *UsageRepository) SumByWallet(ctx context.Context, walletID string) (decimal.Decimal, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.sumByWalletPostgres(ctx, walletID)
	default:
		return decimal.Zero, storage.NewUnsupportedDriverError(r.driver.Active, "SumByWallet")
	}
}

func (r *UsageRepository) FindAccountingHistory(ctx context.Context, filter AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findAccountingHistoryPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindAccountingHistory")
	}
}
