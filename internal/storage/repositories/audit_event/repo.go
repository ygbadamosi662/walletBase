package audit_event

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ AuditEventStore = (*AuditEventRepository)(nil)

// AuditEventRepository dispatches AuditEventStore calls to the active storage driver.
type AuditEventRepository struct {
	driver *storage.Driver
}

// NewAuditEventRepository creates a new AuditEventRepository.
func NewAuditEventRepository(driver *storage.Driver) (*AuditEventRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &AuditEventRepository{driver: driver}, nil
}

func (r *AuditEventRepository) Save(ctx context.Context, dto SaveAuditEventDTO) (*models.AuditEvent, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *AuditEventRepository) FindByID(ctx context.Context, id string) (*models.AuditEvent, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *AuditEventRepository) FindByFilter(ctx context.Context, filter AuditEventFilter) (*repositories.PaginationDTO[*models.AuditEvent], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *AuditEventRepository) Update(context.Context, SaveAuditEventDTO) error {
	return fmt.Errorf("audit events are immutable")
}

func (r *AuditEventRepository) Delete(context.Context, string) error {
	return fmt.Errorf("audit events are immutable")
}
