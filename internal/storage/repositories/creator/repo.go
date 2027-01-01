package creator

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ CreatorStore = (*CreatorRepository)(nil)

// CreatorRepository dispatches CreatorStore calls to the active storage driver.
type CreatorRepository struct {
	driver *storage.Driver
}

// NewCreatorRepository creates a new CreatorRepository.
func NewCreatorRepository(driver *storage.Driver) (*CreatorRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &CreatorRepository{driver: driver}, nil
}

func (r *CreatorRepository) Save(ctx context.Context, dto SaveCreatorDTO) (*models.Creator, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *CreatorRepository) FindByID(ctx context.Context, id string) (*models.Creator, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *CreatorRepository) FindByFilter(ctx context.Context, filter CreatorFilter) (*repositories.PaginationDTO[*models.Creator], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *CreatorRepository) Update(ctx context.Context, dto SaveCreatorDTO) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updatePostgres(ctx, dto)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Update")
	}
}

func (r *CreatorRepository) Delete(ctx context.Context, id string) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.deletePostgres(ctx, id)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Delete")
	}
}
