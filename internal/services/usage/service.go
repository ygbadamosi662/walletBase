package usage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	userepo "wallet-base/internal/storage/repositories/usage"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// CreateInput defines parameters for recording an immutable Usage against a Wallet.
type CreateInput struct {
	DomainID  string                 `json:"domain_id"`
	WalletID  string                 `json:"wallet_id"`
	Quantity  string                 `json:"quantity"`
	Reference *models.TypedReference `json:"reference"`
}

// Service manages Usage accounting records with concurrency-safe balance enforcement.
type Service struct {
	store        userepo.UsageStore
	domains      domrepo.DomainStore
	customValues cvrepo.CustomValueStore
	wallets      walletrepo.WalletStore
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new usage Service.
func NewService(
	store userepo.UsageStore,
	domains domrepo.DomainStore,
	customValues cvrepo.CustomValueStore,
	wallets walletrepo.WalletStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:        store,
		domains:      domains,
		customValues: customValues,
		wallets:      wallets,
		txMgr:        txMgr,
		audit:        auditSvc,
	}
}

// Create records an immutable Usage atomically after locking the wallet and verifying available balance.
func (s *Service) Create(ctx context.Context, creatorID string, in CreateInput) (*models.Usage, error) {
	domainID := strings.TrimSpace(in.DomainID)
	walletID := strings.TrimSpace(in.WalletID)
	rawQty := strings.TrimSpace(in.Quantity)

	verrs := &models.ValidationErrors{}
	if domainID == "" {
		verrs.Add("domain_id", "required", "domain_id is required")
	}
	if walletID == "" {
		verrs.Add("wallet_id", "required", "wallet_id is required")
	}
	qty, parseErr := decimal.NewFromString(rawQty)
	if rawQty == "" || parseErr != nil || !qty.GreaterThan(decimal.Zero) {
		verrs.Add("quantity", "invalid", "quantity must be a strictly positive decimal")
	}
	var normRef models.TypedReference
	if in.Reference == nil {
		verrs.Add("reference", "required", "reference is required for usage")
	} else if refErrs := in.Reference.Validate("reference"); refErrs != nil {
		verrs.Errors = append(verrs.Errors, refErrs.Errors...)
	} else {
		normRef = in.Reference.Normalize()
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.Usage
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.domains.FindByID(txCtx, domainID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: domain not found", models.ErrValidation)
			}
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the domain owner can record usage", models.ErrForbidden)
		}
		if dom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: domain must be active to record usage", models.ErrConflict)
		}

		cv, err := s.customValues.FindByID(txCtx, dom.CustomValueID)
		if err != nil {
			return err
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: custom value must be active to record usage", models.ErrConflict)
		}

		// Lock the wallet row to serialize concurrent usage balance checks.
		wal, err := s.wallets.LockForUpdate(txCtx, walletID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: wallet not found", models.ErrValidation)
			}
			return err
		}
		if wal.DomainID != dom.ID {
			return fmt.Errorf("%w: wallet does not belong to the domain", models.ErrConflict)
		}
		if wal.Status != models.WalletStatusActive {
			return fmt.Errorf("%w: wallet must be active to record usage", models.ErrConflict)
		}

		avail, err := s.wallets.GetWalletBalance(txCtx, wal.ID)
		if err != nil {
			return fmt.Errorf("check wallet balance: %w", err)
		}
		if avail.LessThan(qty) {
			return fmt.Errorf("%w: insufficient wallet balance (available %s, requested %s)", models.ErrConflict, avail.String(), qty.String())
		}

		u, err := s.store.Save(txCtx, userepo.SaveUsageDTO{
			ID:            uuid.NewString(),
			DomainID:      dom.ID,
			WalletID:      wal.ID,
			CustomValueID: cv.ID,
			Quantity:      qty,
			Reference:     normRef,
		})
		if err != nil {
			return err
		}
		created = u

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "usage",
				ResourceID:   &u.ID,
				Operation:    "usage.created",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata: map[string]any{
					"wallet_id":      wal.ID,
					"quantity":       qty.String(),
					"reference_type": normRef.Type,
					"reference_id":   normRef.ReferenceID,
				},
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

// Get retrieves a Usage by ID after verifying domain ownership.
func (s *Service) Get(ctx context.Context, creatorID, usageID string) (*models.Usage, error) {
	if strings.TrimSpace(usageID) == "" {
		return nil, fmt.Errorf("%w: usage_id is required", models.ErrValidation)
	}
	u, err := s.store.FindByID(ctx, usageID)
	if err != nil {
		return nil, err
	}
	dom, err := s.domains.FindByID(ctx, u.DomainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: usage belongs to a domain owned by another creator", models.ErrForbidden)
	}
	return u, nil
}

// List retrieves Usage records matching the filter after verifying domain/wallet ownership.
func (s *Service) List(ctx context.Context, creatorID string, filter userepo.UsageFilter) (*repositories.PaginationDTO[*models.Usage], error) {
	if strings.TrimSpace(filter.DomainID) != "" {
		dom, err := s.domains.FindByID(ctx, filter.DomainID)
		if err != nil {
			return nil, err
		}
		if dom.CreatorID != creatorID {
			return nil, fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
	} else if strings.TrimSpace(filter.WalletID) != "" {
		wal, err := s.wallets.FindByID(ctx, filter.WalletID)
		if err != nil {
			return nil, err
		}
		dom, err := s.domains.FindByID(ctx, wal.DomainID)
		if err != nil {
			return nil, err
		}
		if dom.CreatorID != creatorID {
			return nil, fmt.Errorf("%w: wallet belongs to another creator's domain", models.ErrForbidden)
		}
		filter.DomainID = dom.ID
	} else {
		return nil, fmt.Errorf("%w: domain_id or wallet_id is required", models.ErrValidation)
	}
	return s.store.FindByFilter(ctx, filter)
}
