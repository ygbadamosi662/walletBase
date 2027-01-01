package position

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ PositionStore = (*PositionRepository)(nil)

// PositionRepository dispatches PositionStore calls to the active storage driver.
type PositionRepository struct {
	driver *storage.Driver
}

// NewPositionRepository creates a new PositionRepository.
func NewPositionRepository(driver *storage.Driver) (*PositionRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &PositionRepository{driver: driver}, nil
}

func (r *PositionRepository) Save(ctx context.Context, dto SavePositionDTO) (*models.Position, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *PositionRepository) FindByID(ctx context.Context, id string) (*models.Position, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *PositionRepository) FindByFilter(ctx context.Context, filter PositionFilter) (*repositories.PaginationDTO[*models.Position], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *PositionRepository) FindAllByFilter(ctx context.Context, filter PositionFilter) ([]*models.Position, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findAllByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindAllByFilter")
	}
}

func (r *PositionRepository) Update(context.Context, SavePositionDTO) error {
	return fmt.Errorf("positions are immutable")
}

func (r *PositionRepository) Delete(context.Context, string) error {
	return fmt.Errorf("positions are immutable")
}

func (r *PositionRepository) MarkSettled(ctx context.Context, id string) (*models.Position, bool, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.markSettledPostgres(ctx, id)
	default:
		return nil, false, storage.NewUnsupportedDriverError(r.driver.Active, "MarkSettled")
	}
}

func (r *PositionRepository) SumByWallet(ctx context.Context, walletID string) (decimal.Decimal, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.sumByWalletPostgres(ctx, walletID)
	default:
		return decimal.Zero, storage.NewUnsupportedDriverError(r.driver.Active, "SumByWallet")
	}
}
