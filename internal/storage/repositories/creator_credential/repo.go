package creator_credential

import (
	"context"
	"fmt"
	"time"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ CreatorCredentialStore = (*CreatorCredentialRepository)(nil)

// CreatorCredentialRepository dispatches CreatorCredentialStore calls to the active storage driver.
type CreatorCredentialRepository struct {
	driver *storage.Driver
}

// NewCreatorCredentialRepository creates a new CreatorCredentialRepository.
func NewCreatorCredentialRepository(driver *storage.Driver) (*CreatorCredentialRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &CreatorCredentialRepository{driver: driver}, nil
}

func (r *CreatorCredentialRepository) Save(ctx context.Context, dto SaveCreatorCredentialDTO) (*models.CreatorCredential, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *CreatorCredentialRepository) FindByID(ctx context.Context, id string) (*models.CreatorCredential, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *CreatorCredentialRepository) FindByFilter(ctx context.Context, filter CreatorCredentialFilter) (*repositories.PaginationDTO[*models.CreatorCredential], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *CreatorCredentialRepository) Update(ctx context.Context, _ SaveCreatorCredentialDTO) error {
	return fmt.Errorf("creator credentials are immutable")
}

func (r *CreatorCredentialRepository) Delete(ctx context.Context, id string) error {
	return r.Revoke(ctx, "", id, time.Now().UTC())
}

func (r *CreatorCredentialRepository) FindByKeyPrefix(ctx context.Context, keyPrefix string) (*models.CreatorCredential, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByKeyPrefixPostgres(ctx, keyPrefix)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByKeyPrefix")
	}
}

func (r *CreatorCredentialRepository) ListByCreator(ctx context.Context, creatorID string) ([]models.CreatorCredential, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listByCreatorPostgres(ctx, creatorID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListByCreator")
	}
}

func (r *CreatorCredentialRepository) Revoke(ctx context.Context, creatorID, credentialID string, revokedAt time.Time) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.revokePostgres(ctx, creatorID, credentialID, revokedAt)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "Revoke")
	}
}

func (r *CreatorCredentialRepository) TouchLastUsed(ctx context.Context, credentialID string, usedAt time.Time) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.touchLastUsedPostgres(ctx, credentialID, usedAt)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "TouchLastUsed")
	}
}
