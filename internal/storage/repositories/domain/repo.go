package domain

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ DomainStore = (*DomainRepository)(nil)

// DomainRepository dispatches DomainStore calls to the active storage driver.
type DomainRepository struct {
	driver *storage.Driver
}

// NewDomainRepository creates a new DomainRepository.
func NewDomainRepository(driver *storage.Driver) (*DomainRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &DomainRepository{driver: driver}, nil
}

func (r *DomainRepository) Save(ctx context.Context, dto SaveDomainDTO) (*models.Domain, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *DomainRepository) FindByID(ctx context.Context, id string) (*models.Domain, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *DomainRepository) FindByCustomValueID(ctx context.Context, customValueID string) (*models.Domain, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByCustomValueIDPostgres(ctx, customValueID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByCustomValueID")
	}
}

func (r *DomainRepository) FindByFilter(ctx context.Context, filter DomainFilter) (*repositories.PaginationDTO[*models.Domain], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *DomainRepository) Update(ctx context.Context, dto SaveDomainDTO) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updatePostgres(ctx, dto)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Update")
	}
}

func (r *DomainRepository) UpdateStatus(ctx context.Context, id string, status models.DomainStatus, reason string) (*models.Domain, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateStatusPostgres(ctx, id, status, reason)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateStatus")
	}
}

func (r *DomainRepository) Delete(ctx context.Context, id string) error {
	_, err := r.UpdateStatus(ctx, id, models.DomainStatusRetired, "")
	return err
}
