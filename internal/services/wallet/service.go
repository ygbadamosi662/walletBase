package wallet

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	domrepo "wallet-base/internal/storage/repositories/domain"
	posrepo "wallet-base/internal/storage/repositories/position"
	userepo "wallet-base/internal/storage/repositories/usage"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// CreateInput defines parameters for creating a Wallet inside a Domain.
type CreateInput struct {
	DomainID  string                 `json:"domain_id"`
	OwnerType models.WalletOwnerType `json:"owner_type"`
	OwnerID   string                 `json:"owner_id"`
}

// Service manages Wallet identity and lifecycle within Domains.
type Service struct {
	store     walletrepo.WalletStore
	domains   domrepo.DomainStore
	positions posrepo.PositionStore
	usages    userepo.UsageStore
	txMgr     repositories.TxManager
	audit     *audit.Service
}

// NewService creates a new wallet Service.
func NewService(
	store walletrepo.WalletStore,
	domains domrepo.DomainStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:   store,
		domains: domains,
		txMgr:   txMgr,
		audit:   auditSvc,
	}
}

// SetAccountingStores attaches Position and Usage stores for balance and ledger queries.
func (s *Service) SetAccountingStores(positions posrepo.PositionStore, usages userepo.UsageStore) {
	s.positions = positions
	s.usages = usages
}

// Create creates an individual-owned or domain-owned wallet inside an active Domain.
func (s *Service) Create(ctx context.Context, creatorID string, in CreateInput) (*models.Wallet, error) {
	domainID := strings.TrimSpace(in.DomainID)
	ownerID := strings.TrimSpace(in.OwnerID)

	verrs := &models.ValidationErrors{}
	if domainID == "" {
		verrs.Add("domain_id", "required", "domain_id is required")
	}
	if !in.OwnerType.IsValid() {
		verrs.Add("owner_type", "invalid", "owner_type must be 'individual' or 'domain'")
	}
	if ownerID == "" {
		verrs.Add("owner_id", "required", "owner_id is required")
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.Wallet
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.domains.FindByID(txCtx, domainID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: domain not found", models.ErrValidation)
			}
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the domain owner can create wallets in this domain", models.ErrForbidden)
		}
		if dom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: domain must be active to create wallets", models.ErrConflict)
		}

		if in.OwnerType == models.WalletOwnerTypeDomain {
			if _, err := s.domains.FindByID(txCtx, ownerID); err != nil {
				if errors.Is(err, models.ErrNotFound) {
					return fmt.Errorf("%w: owning domain not found", models.ErrValidation)
				}
				return err
			}
		}

		w, err := s.store.Save(txCtx, walletrepo.SaveWalletDTO{
			ID:        uuid.NewString(),
			DomainID:  dom.ID,
			OwnerType: in.OwnerType,
			OwnerID:   ownerID,
			Status:    models.WalletStatusActive,
		})
		if err != nil {
			return err
		}
		created = w

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "wallet",
				ResourceID:   &w.ID,
				Operation:    "wallet.created",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata: map[string]any{
					"owner_type": w.OwnerType,
					"owner_id":   w.OwnerID,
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

// Get retrieves a Wallet by ID after verifying domain ownership.
func (s *Service) Get(ctx context.Context, creatorID, walletID string) (*models.Wallet, error) {
	if strings.TrimSpace(walletID) == "" {
		return nil, fmt.Errorf("%w: wallet_id is required", models.ErrValidation)
	}
	w, err := s.store.FindByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	dom, err := s.domains.FindByID(ctx, w.DomainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: wallet belongs to a domain owned by another creator", models.ErrForbidden)
	}
	return w, nil
}

// List retrieves Wallets in a Domain owned by creatorID.
func (s *Service) List(ctx context.Context, creatorID string, filter walletrepo.WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
	if strings.TrimSpace(filter.DomainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}
	dom, err := s.domains.FindByID(ctx, filter.DomainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
	}
	return s.store.FindByFilter(ctx, filter)
}

// Activate activates an inactive Wallet within an active Domain.
func (s *Service) Activate(ctx context.Context, creatorID, walletID string) (*models.Wallet, error) {
	return s.transitionStatus(ctx, creatorID, walletID, models.WalletStatusActive, "wallet.activated")
}

// Deactivate temporarily deactivates an active Wallet.
func (s *Service) Deactivate(ctx context.Context, creatorID, walletID string) (*models.Wallet, error) {
	return s.transitionStatus(ctx, creatorID, walletID, models.WalletStatusInactive, "wallet.deactivated")
}

// Close permanently closes a Wallet when its balance is zero.
func (s *Service) Close(ctx context.Context, creatorID, walletID string) (*models.Wallet, error) {
	return s.transitionStatus(ctx, creatorID, walletID, models.WalletStatusClosed, "wallet.closed")
}

// GetBalance returns the wallet's Position total, Usage total, and available balance.
func (s *Service) GetBalance(ctx context.Context, creatorID, walletID string) (*models.WalletBalance, error) {
	if strings.TrimSpace(walletID) == "" {
		return nil, fmt.Errorf("%w: wallet_id is required", models.ErrValidation)
	}
	w, err := s.store.FindByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	dom, err := s.domains.FindByID(ctx, w.DomainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: wallet belongs to a domain owned by another creator", models.ErrForbidden)
	}
	if s.positions == nil || s.usages == nil {
		return nil, fmt.Errorf("accounting stores are not configured")
	}

	posSum, err := s.positions.SumByWallet(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	useSum, err := s.usages.SumByWallet(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	return &models.WalletBalance{
		WalletID:         w.ID,
		DomainID:         dom.ID,
		CustomValueID:    dom.CustomValueID,
		TotalPositions:   posSum,
		TotalUsages:      useSum,
		AvailableBalance: posSum.Sub(useSum),
	}, nil
}

// GetAccountingHistory retrieves chronological Position and Usage records matching the filter.
func (s *Service) GetAccountingHistory(ctx context.Context, creatorID string, filter userepo.AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error) {
	if s.usages == nil {
		return nil, fmt.Errorf("accounting stores are not configured")
	}
	if strings.TrimSpace(filter.DomainID) != "" {
		dom, err := s.domains.FindByID(ctx, filter.DomainID)
		if err != nil {
			return nil, err
		}
		if dom.CreatorID != creatorID {
			return nil, fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
	} else if strings.TrimSpace(filter.WalletID) != "" {
		w, err := s.store.FindByID(ctx, filter.WalletID)
		if err != nil {
			return nil, err
		}
		dom, err := s.domains.FindByID(ctx, w.DomainID)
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
	return s.usages.FindAccountingHistory(ctx, filter)
}

func (s *Service) transitionStatus(ctx context.Context, creatorID, walletID string, target models.WalletStatus, op string) (*models.Wallet, error) {
	if strings.TrimSpace(walletID) == "" {
		return nil, fmt.Errorf("%w: wallet_id is required", models.ErrValidation)
	}

	var updated *models.Wallet
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		w, err := s.store.LockForUpdate(txCtx, walletID)
		if err != nil {
			return err
		}
		dom, err := s.domains.FindByID(txCtx, w.DomainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the domain owner can manage wallets in this domain", models.ErrForbidden)
		}
		if w.Status == models.WalletStatusClosed {
			return fmt.Errorf("%w: closed wallet is terminal and cannot change status", models.ErrConflict)
		}
		if w.Status == target {
			updated = w
			return nil
		}

		if target == models.WalletStatusActive && dom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: cannot activate wallet in a non-active domain", models.ErrConflict)
		}
		if target == models.WalletStatusClosed {
			bal, err := s.store.GetWalletBalance(txCtx, w.ID)
			if err != nil {
				return fmt.Errorf("check wallet balance: %w", err)
			}
			if !bal.IsZero() {
				return fmt.Errorf("%w: cannot close wallet with non-zero balance", models.ErrConflict)
			}
		}

		res, err := s.store.UpdateStatus(txCtx, w.ID, target)
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "wallet",
				ResourceID:   &w.ID,
				Operation:    op,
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
