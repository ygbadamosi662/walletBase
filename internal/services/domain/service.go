package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// CreateInput defines parameters for establishing a Domain over a CustomValue.
type CreateInput struct {
	CustomValueID string `json:"custom_value_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
}

// UpdateInput defines descriptive fields that may be updated on an existing Domain.
type UpdateInput struct {
	DomainID    string `json:"domain_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Service manages Domains established over CustomValues.
type Service struct {
	store        domrepo.DomainStore
	customValues cvrepo.CustomValueStore
	wallets      walletrepo.WalletStore
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new domain Service.
func NewService(
	store domrepo.DomainStore,
	customValues cvrepo.CustomValueStore,
	wallets walletrepo.WalletStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:        store,
		customValues: customValues,
		wallets:      wallets,
		txMgr:        txMgr,
		audit:        auditSvc,
	}
}

// Create establishes a new Domain over an existing active CustomValue owned by creatorID.
func (s *Service) Create(ctx context.Context, creatorID string, in CreateInput) (*models.Domain, error) {
	cvID := strings.TrimSpace(in.CustomValueID)
	name := strings.TrimSpace(in.Name)

	verrs := &models.ValidationErrors{}
	if cvID == "" {
		verrs.Add("custom_value_id", "required", "custom_value_id is required")
	}
	if name == "" {
		verrs.Add("name", "required", "name is required")
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.Domain
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.customValues.FindByID(txCtx, cvID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: custom value not found", models.ErrValidation)
			}
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: only the custom value creator can establish its domain", models.ErrForbidden)
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: custom value must be active to establish a domain", models.ErrConflict)
		}

		existing, err := s.store.FindByCustomValueID(txCtx, cv.ID)
		if err != nil && !errors.Is(err, models.ErrNotFound) {
			return err
		}
		if existing != nil {
			return fmt.Errorf("%w: custom value already has an associated domain", models.ErrConflict)
		}

		dom, err := s.store.Save(txCtx, domrepo.SaveDomainDTO{
			ID:            uuid.NewString(),
			CreatorID:     creatorID,
			CustomValueID: cv.ID,
			Name:          name,
			Description:   strings.TrimSpace(in.Description),
			Status:        models.DomainStatusActive,
		})
		if err != nil {
			return err
		}
		created = dom

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain",
				ResourceID:   &dom.ID,
				Operation:    "domain.created",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata:     map[string]any{"custom_value_id": cv.ID},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// Get retrieves a Domain owned by creatorID.
func (s *Service) Get(ctx context.Context, creatorID, domainID string) (*models.Domain, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}
	dom, err := s.store.FindByID(ctx, domainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
	}
	return dom, nil
}

// List retrieves Domains owned by creatorID.
func (s *Service) List(ctx context.Context, creatorID string, status *models.DomainStatus, page, size int) (*repositories.PaginationDTO[*models.Domain], error) {
	return s.store.FindByFilter(ctx, domrepo.DomainFilter{
		CreatorID: creatorID,
		Status:    status,
		Page:      page,
		Size:      size,
	})
}

// Update modifies descriptive metadata (name, description) of a Domain.
func (s *Service) Update(ctx context.Context, creatorID string, in UpdateInput) (*models.Domain, error) {
	name := strings.TrimSpace(in.Name)
	if strings.TrimSpace(in.DomainID) == "" || name == "" {
		return nil, fmt.Errorf("%w: domain_id and name are required", models.ErrValidation)
	}

	var updated *models.Domain
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.store.FindByID(txCtx, in.DomainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		if dom.Status == models.DomainStatusRetired {
			return fmt.Errorf("%w: retired domain cannot be updated", models.ErrConflict)
		}

		if err := s.store.Update(txCtx, domrepo.SaveDomainDTO{
			ID:          dom.ID,
			Name:        name,
			Description: strings.TrimSpace(in.Description),
		}); err != nil {
			return err
		}
		refetched, err := s.store.FindByID(txCtx, dom.ID)
		if err != nil {
			return err
		}
		updated = refetched

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain",
				ResourceID:   &dom.ID,
				Operation:    "domain.updated",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// Deactivate intentionally deactivates an active Domain when its aggregate wallet balance is zero.
func (s *Service) Deactivate(ctx context.Context, creatorID, domainID string) (*models.Domain, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}

	var updated *models.Domain
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.store.FindByID(txCtx, domainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		if dom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: only active domain can be deactivated", models.ErrConflict)
		}

		aggBal, err := s.wallets.GetDomainAggregateBalance(txCtx, dom.ID)
		if err != nil {
			return fmt.Errorf("check domain aggregate balance: %w", err)
		}
		if !aggBal.IsZero() {
			return fmt.Errorf("%w: cannot deactivate domain with non-zero aggregate wallet balance", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, dom.ID, models.DomainStatusInactive, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain",
				ResourceID:   &dom.ID,
				Operation:    "domain.deactivated",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// Reactivate restores an inactive Domain to active when its CustomValue is active.
func (s *Service) Reactivate(ctx context.Context, creatorID, domainID string) (*models.Domain, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}

	var updated *models.Domain
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.store.FindByID(txCtx, domainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		if dom.Status != models.DomainStatusInactive {
			return fmt.Errorf("%w: only inactive domain can be reactivated", models.ErrConflict)
		}

		cv, err := s.customValues.FindByID(txCtx, dom.CustomValueID)
		if err != nil {
			return err
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: associated custom value must be active to reactivate domain", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, dom.ID, models.DomainStatusActive, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain",
				ResourceID:   &dom.ID,
				Operation:    "domain.reactivated",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// Retire permanently retires a Domain when its aggregate wallet balance is zero.
// Retiring a domain does not automatically retire its associated CustomValue.
func (s *Service) Retire(ctx context.Context, creatorID, domainID string) (*models.Domain, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}

	var updated *models.Domain
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.store.FindByID(txCtx, domainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		if dom.Status == models.DomainStatusRetired {
			return fmt.Errorf("%w: domain is already retired", models.ErrConflict)
		}

		aggBal, err := s.wallets.GetDomainAggregateBalance(txCtx, dom.ID)
		if err != nil {
			return fmt.Errorf("check domain aggregate balance: %w", err)
		}
		if !aggBal.IsZero() {
			return fmt.Errorf("%w: cannot retire domain with non-zero aggregate wallet balance", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, dom.ID, models.DomainStatusRetired, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain",
				ResourceID:   &dom.ID,
				Operation:    "domain.retired",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}
