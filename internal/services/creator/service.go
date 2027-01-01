package creator

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	creatorrepo "wallet-base/internal/storage/repositories/creator"
	credrepo "wallet-base/internal/storage/repositories/creator_credential"
)

// Service manages creator identities and API credentials.
type Service struct {
	creators    creatorrepo.CreatorStore
	credentials credrepo.CreatorCredentialStore
	txMgr       repositories.TxManager
	audit       *audit.Service
}

// NewService creates a new creator Service.
func NewService(
	creators creatorrepo.CreatorStore,
	credentials credrepo.CreatorCredentialStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		creators:    creators,
		credentials: credentials,
		txMgr:       txMgr,
		audit:       auditSvc,
	}
}

// CreateCreator creates a new creator and issues its initial API credential.
func (s *Service) CreateCreator(ctx context.Context, name, initialKeyName string) (models.Creator, models.CreatorCredential, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		verrs := &models.ValidationErrors{}
		verrs.Add("name", "required", "creator name is required")
		return models.Creator{}, models.CreatorCredential{}, "", verrs
	}
	if strings.TrimSpace(initialKeyName) == "" {
		initialKeyName = "default"
	}

	creatorID := uuid.NewString()
	credDTO, plaintext, err := generateCredentialDTO(creatorID, initialKeyName)
	if err != nil {
		return models.Creator{}, models.CreatorCredential{}, "", err
	}

	var savedCreator *models.Creator
	var savedCred *models.CreatorCredential

	err = s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		c, err := s.creators.Save(txCtx, creatorrepo.SaveCreatorDTO{
			ID:     creatorID,
			Name:   name,
			Status: models.CreatorStatusActive,
		})
		if err != nil {
			return fmt.Errorf("create creator: %w", err)
		}
		savedCreator = c

		cred, err := s.credentials.Save(txCtx, credDTO)
		if err != nil {
			return fmt.Errorf("create initial creator credential: %w", err)
		}
		savedCred = cred

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &c.ID,
				ResourceType: "creator",
				ResourceID:   &c.ID,
				Operation:    "creator.created",
				ActorType:    "creator",
				ActorID:      c.ID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.Creator{}, models.CreatorCredential{}, "", err
	}

	return *savedCreator, *savedCred, plaintext, nil
}

// GetCreator returns the creator by ID.
func (s *Service) GetCreator(ctx context.Context, creatorID string) (models.Creator, error) {
	c, err := s.creators.FindByID(ctx, creatorID)
	if err != nil {
		return models.Creator{}, err
	}
	return *c, nil
}

// ValidateAPIKey verifies a bearer/body API key and returns the owning Creator and credential.
func (s *Service) ValidateAPIKey(ctx context.Context, rawKey string) (models.Creator, models.CreatorCredential, error) {
	rawKey = strings.TrimSpace(rawKey)
	prefix, secret, ok := parseAPIKey(rawKey)
	if !ok {
		return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: malformed api key", models.ErrUnauthorized)
	}

	cred, err := s.credentials.FindByKeyPrefix(ctx, prefix)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: invalid api key", models.ErrUnauthorized)
		}
		return models.Creator{}, models.CreatorCredential{}, err
	}
	if cred.RevokedAt != nil {
		return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: api key revoked", models.ErrUnauthorized)
	}

	expectedHash := hashSecret(secret)
	if subtle.ConstantTimeCompare([]byte(cred.KeyHash), []byte(expectedHash)) != 1 {
		return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: invalid api key", models.ErrUnauthorized)
	}

	cr, err := s.creators.FindByID(ctx, cred.CreatorID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: creator not found", models.ErrUnauthorized)
		}
		return models.Creator{}, models.CreatorCredential{}, err
	}
	if cr.Status != models.CreatorStatusActive {
		return models.Creator{}, models.CreatorCredential{}, fmt.Errorf("%w: creator is not active", models.ErrUnauthorized)
	}

	// Best-effort last_used_at update; do not fail auth if touch fails.
	_ = s.credentials.TouchLastUsed(ctx, cred.ID, time.Now().UTC())

	return *cr, *cred, nil
}

// ListCredentials returns all credentials for a creator.
func (s *Service) ListCredentials(ctx context.Context, creatorID string) ([]models.CreatorCredential, error) {
	return s.credentials.ListByCreator(ctx, creatorID)
}

// IssueCredential issues a new API key for a creator.
func (s *Service) IssueCredential(ctx context.Context, creatorID, name string) (models.CreatorCredential, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "api-key"
	}
	dto, plaintext, err := generateCredentialDTO(creatorID, name)
	if err != nil {
		return models.CreatorCredential{}, "", err
	}

	var saved *models.CreatorCredential
	err = s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cred, err := s.credentials.Save(txCtx, dto)
		if err != nil {
			return err
		}
		saved = cred
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "creator_credential",
				ResourceID:   &cred.ID,
				Operation:    "creator_credential.issued",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.CreatorCredential{}, "", err
	}
	return *saved, plaintext, nil
}

// RotateCredential revokes an existing credential and issues a replacement in one transaction.
func (s *Service) RotateCredential(ctx context.Context, creatorID, credentialID string) (models.CreatorCredential, string, error) {
	existing, err := s.credentials.FindByID(ctx, credentialID)
	if err != nil {
		return models.CreatorCredential{}, "", err
	}
	if existing.CreatorID != creatorID {
		return models.CreatorCredential{}, "", fmt.Errorf("%w: credential does not belong to creator", models.ErrForbidden)
	}

	dto, plaintext, err := generateCredentialDTO(creatorID, existing.Name)
	if err != nil {
		return models.CreatorCredential{}, "", err
	}

	var saved *models.CreatorCredential
	err = s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if err := s.credentials.Revoke(txCtx, creatorID, credentialID, time.Now().UTC()); err != nil {
			return err
		}
		cred, err := s.credentials.Save(txCtx, dto)
		if err != nil {
			return err
		}
		saved = cred
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "creator_credential",
				ResourceID:   &cred.ID,
				Operation:    "creator_credential.rotated",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata:     map[string]any{"replaced_credential_id": credentialID},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.CreatorCredential{}, "", err
	}
	return *saved, plaintext, nil
}

// RevokeCredential revokes an API credential belonging to the creator.
func (s *Service) RevokeCredential(ctx context.Context, creatorID, credentialID string) error {
	return s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if err := s.credentials.Revoke(txCtx, creatorID, credentialID, time.Now().UTC()); err != nil {
			return err
		}
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "creator_credential",
				ResourceID:   &credentialID,
				Operation:    "creator_credential.revoked",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func generateCredentialDTO(creatorID, name string) (credrepo.SaveCreatorCredentialDTO, string, error) {
	prefixBytes := make([]byte, 6)
	if _, err := rand.Read(prefixBytes); err != nil {
		return credrepo.SaveCreatorCredentialDTO{}, "", fmt.Errorf("generate key prefix: %w", err)
	}
	secretBytes := make([]byte, 24)
	if _, err := rand.Read(secretBytes); err != nil {
		return credrepo.SaveCreatorCredentialDTO{}, "", fmt.Errorf("generate key secret: %w", err)
	}

	prefix := "wb_" + hex.EncodeToString(prefixBytes)
	secret := hex.EncodeToString(secretBytes)
	plaintext := prefix + "." + secret

	return credrepo.SaveCreatorCredentialDTO{
		ID:        uuid.NewString(),
		CreatorID: creatorID,
		Name:      strings.TrimSpace(name),
		KeyPrefix: prefix,
		KeyHash:   hashSecret(secret),
	}, plaintext, nil
}

func parseAPIKey(raw string) (prefix, secret string, ok bool) {
	parts := strings.SplitN(raw, ".", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
