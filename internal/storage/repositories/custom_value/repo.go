package custom_value

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ CustomValueStore = (*CustomValueRepository)(nil)

// CustomValueRepository dispatches CustomValueStore calls to the active storage driver.
type CustomValueRepository struct {
	driver *storage.Driver
}

// NewCustomValueRepository creates a new CustomValueRepository.
func NewCustomValueRepository(driver *storage.Driver) (*CustomValueRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &CustomValueRepository{driver: driver}, nil
}

func (r *CustomValueRepository) Save(ctx context.Context, dto SaveCustomValueDTO) (*models.CustomValue, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *CustomValueRepository) FindByID(ctx context.Context, id string) (*models.CustomValue, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *CustomValueRepository) FindByFilter(ctx context.Context, filter CustomValueFilter) (*repositories.PaginationDTO[*models.CustomValue], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *CustomValueRepository) Update(ctx context.Context, dto SaveCustomValueDTO) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updatePostgres(ctx, dto)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Update")
	}
}

func (r *CustomValueRepository) UpdateStatus(ctx context.Context, id string, status models.CustomValueStatus, reason string) (*models.CustomValue, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateStatusPostgres(ctx, id, status, reason)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateStatus")
	}
}

func (r *CustomValueRepository) Delete(ctx context.Context, id string) error {
	_, err := r.UpdateStatus(ctx, id, models.CustomValueStatusRetired, "")
	return err
}
