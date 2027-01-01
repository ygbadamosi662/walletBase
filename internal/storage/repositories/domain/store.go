package domain

import (
	"context"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// DomainStore defines persistence operations for Domains.
type DomainStore interface {
	repositories.BaseRepo[
		string,
		SaveDomainDTO,
		DomainFilter,
		*models.Domain,
	]

	FindByCustomValueID(ctx context.Context, customValueID string) (*models.Domain, error)
	UpdateStatus(ctx context.Context, id string, status models.DomainStatus, reason string) (*models.Domain, error)
}
