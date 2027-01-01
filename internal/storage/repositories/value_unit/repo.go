package value_unit

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ ValueUnitStore = (*ValueUnitRepository)(nil)

// ValueUnitRepository dispatches ValueUnitStore calls to the active storage driver.
type ValueUnitRepository struct {
	driver *storage.Driver
}

// NewValueUnitRepository creates a new ValueUnitRepository.
func NewValueUnitRepository(driver *storage.Driver) (*ValueUnitRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &ValueUnitRepository{driver: driver}, nil
}

func (r *ValueUnitRepository) Save(ctx context.Context, dto SaveValueUnitDTO) (*models.ValueUnit, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *ValueUnitRepository) FindByID(ctx context.Context, id string) (*models.ValueUnit, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *ValueUnitRepository) FindByCode(ctx context.Context, code string) (*models.ValueUnit, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByCodePostgres(ctx, code)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByCode")
	}
}

func (r *ValueUnitRepository) FindByFilter(ctx context.Context, filter ValueUnitFilter) (*repositories.PaginationDTO[*models.ValueUnit], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *ValueUnitRepository) Update(ctx context.Context, dto SaveValueUnitDTO) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updatePostgres(ctx, dto)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Update")
	}
}

func (r *ValueUnitRepository) UpdateStatus(ctx context.Context, id string, status models.ValueUnitStatus) (*models.ValueUnit, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateStatusPostgres(ctx, id, status)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateStatus")
	}
}

func (r *ValueUnitRepository) Delete(ctx context.Context, id string) error {
	_, err := r.UpdateStatus(ctx, id, models.ValueUnitStatusRetired)
	return err
}
