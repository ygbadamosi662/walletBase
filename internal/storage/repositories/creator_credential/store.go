package creator_credential

import (
	"context"
	"time"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// CreatorCredentialStore defines persistence operations for CreatorCredentials.
type CreatorCredentialStore interface {
	repositories.BaseRepo[
		string,
		SaveCreatorCredentialDTO,
		CreatorCredentialFilter,
		*models.CreatorCredential,
	]

	FindByKeyPrefix(ctx context.Context, keyPrefix string) (*models.CreatorCredential, error)
	ListByCreator(ctx context.Context, creatorID string) ([]models.CreatorCredential, error)
	Revoke(ctx context.Context, creatorID, credentialID string, revokedAt time.Time) error
	TouchLastUsed(ctx context.Context, credentialID string, usedAt time.Time) error
}
