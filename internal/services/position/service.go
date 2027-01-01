package position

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
	posrepo "wallet-base/internal/storage/repositories/position"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// CreateInput defines parameters for issuing a Position to a Wallet.
type CreateInput struct {
	DomainID  string                 `json:"domain_id"`
	WalletID  string                 `json:"wallet_id"`
	Quantity  string                 `json:"quantity"`
	Reference *models.TypedReference `json:"reference,omitempty"`
}

// BulkSettleInput defines selection criteria for settling multiple Positions.
type BulkSettleInput struct {
	DomainID      string   `json:"domain_id"`
	PositionIDs   []string `json:"position_ids"`
	WalletID      string   `json:"wallet_id"`
	WalletIDs     []string `json:"wallet_ids"`
	ReferenceType string   `json:"reference_type"`
	ReferenceID   string   `json:"reference_id"`
}

// BulkSettleOutcome reports the independent result for a single Position in a bulk settle call.
type BulkSettleOutcome struct {
	PositionID string `json:"position_id"`
	Status     string `json:"status"` // "settled", "already_settled", "failed"
	Error      string `json:"error,omitempty"`
}

// BulkSettleResult aggregates per-position outcomes.
type BulkSettleResult struct {
	Outcomes []BulkSettleOutcome `json:"outcomes"`
}

// Service manages Position issuance and settlement tracking.
type Service struct {
	store        posrepo.PositionStore
	domains      domrepo.DomainStore
	customValues cvrepo.CustomValueStore
	wallets      walletrepo.WalletStore
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new position Service.
func NewService(
	store posrepo.PositionStore,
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

// Create issues a new immutable Position to an active Wallet in an active Domain.
func (s *Service) Create(ctx context.Context, creatorID string, in CreateInput) (*models.Position, error) {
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
	var normRef *models.TypedReference
	if in.Reference != nil {
		if refErrs := in.Reference.Validate("reference"); refErrs != nil {
			verrs.Errors = append(verrs.Errors, refErrs.Errors...)
		} else {
			n := in.Reference.Normalize()
			normRef = &n
		}
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.Position
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.domains.FindByID(txCtx, domainID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: domain not found", models.ErrValidation)
			}
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the domain owner can issue positions", models.ErrForbidden)
		}
		if dom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: domain must be active to issue positions", models.ErrConflict)
		}

		cv, err := s.customValues.FindByID(txCtx, dom.CustomValueID)
		if err != nil {
			return err
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: custom value must be active to issue positions", models.ErrConflict)
		}

		wal, err := s.wallets.LockForUpdate(txCtx, walletID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: wallet not found", models.ErrValidation)
			}
			return err
		}
		if wal.DomainID != dom.ID {
			return fmt.Errorf("%w: wallet does not belong to the issuing domain", models.ErrConflict)
		}
		if wal.Status != models.WalletStatusActive {
			return fmt.Errorf("%w: wallet must be active to receive positions", models.ErrConflict)
		}

		pos, err := s.store.Save(txCtx, posrepo.SavePositionDTO{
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
		created = pos

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "position",
				ResourceID:   &pos.ID,
				Operation:    "position.created",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata: map[string]any{
					"wallet_id": wal.ID,
					"quantity":  qty.String(),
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

// Get retrieves a Position by ID after verifying domain ownership.
func (s *Service) Get(ctx context.Context, creatorID, positionID string) (*models.Position, error) {
	if strings.TrimSpace(positionID) == "" {
		return nil, fmt.Errorf("%w: position_id is required", models.ErrValidation)
	}
	pos, err := s.store.FindByID(ctx, positionID)
	if err != nil {
		return nil, err
	}
	dom, err := s.domains.FindByID(ctx, pos.DomainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: position belongs to a domain owned by another creator", models.ErrForbidden)
	}
	return pos, nil
}

// List retrieves Positions matching the filter after verifying domain/wallet ownership.
func (s *Service) List(ctx context.Context, creatorID string, filter posrepo.PositionFilter) (*repositories.PaginationDTO[*models.Position], error) {
	if err := s.authorizeFilter(ctx, creatorID, &filter); err != nil {
		return nil, err
	}
	return s.store.FindByFilter(ctx, filter)
}

// Settle marks a single Position as settled (one-way false -> true, idempotent).
func (s *Service) Settle(ctx context.Context, creatorID, positionID string) (*models.Position, error) {
	pos, _, err := s.settleOne(ctx, creatorID, positionID)
	return pos, err
}

func (s *Service) settleOne(ctx context.Context, creatorID, positionID string) (*models.Position, bool, error) {
	if strings.TrimSpace(positionID) == "" {
		return nil, false, fmt.Errorf("%w: position_id is required", models.ErrValidation)
	}

	var settledPos *models.Position
	var alreadySettled bool
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		pos, err := s.store.FindByID(txCtx, positionID)
		if err != nil {
			return err
		}
		dom, err := s.domains.FindByID(txCtx, pos.DomainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the domain owner can settle positions", models.ErrForbidden)
		}

		updated, already, err := s.store.MarkSettled(txCtx, pos.ID)
		if err != nil {
			return err
		}
		settledPos = updated
		alreadySettled = already

		if !already && s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "position",
				ResourceID:   &pos.ID,
				Operation:    "position.settled",
				ActorType:    "creator",
				ActorID:      creatorID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return settledPos, alreadySettled, nil
}

// BulkSettle settles multiple Positions independently by explicit IDs, wallet(s), or domain criteria.
// A failure on one Position does not prevent other valid Positions from being settled.
func (s *Service) BulkSettle(ctx context.Context, creatorID string, in BulkSettleInput) (*BulkSettleResult, error) {
	targetIDs, err := s.resolveBulkTargets(ctx, creatorID, in)
	if err != nil {
		return nil, err
	}

	outcomes := make([]BulkSettleOutcome, 0, len(targetIDs))
	for _, id := range targetIDs {
		_, already, settleErr := s.settleOne(ctx, creatorID, id)
		if settleErr != nil {
			outcomes = append(outcomes, BulkSettleOutcome{
				PositionID: id,
				Status:     "failed",
				Error:      settleErr.Error(),
			})
			continue
		}
		status := "settled"
		if already {
			status = "already_settled"
		}
		outcomes = append(outcomes, BulkSettleOutcome{
			PositionID: id,
			Status:     status,
		})
	}
	return &BulkSettleResult{Outcomes: outcomes}, nil
}

func (s *Service) resolveBulkTargets(ctx context.Context, creatorID string, in BulkSettleInput) ([]string, error) {
	seen := make(map[string]struct{})
	var ids []string
	addID := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}

	for _, id := range in.PositionIDs {
		addID(id)
	}

	if len(in.PositionIDs) > 0 && strings.TrimSpace(in.WalletID) == "" && len(in.WalletIDs) == 0 && strings.TrimSpace(in.DomainID) == "" {
		return ids, nil
	}

	unsettled := false
	filter := posrepo.PositionFilter{
		DomainID:      strings.TrimSpace(in.DomainID),
		WalletID:      strings.TrimSpace(in.WalletID),
		WalletIDs:     in.WalletIDs,
		Settled:       &unsettled,
		ReferenceType: strings.TrimSpace(in.ReferenceType),
		ReferenceID:   strings.TrimSpace(in.ReferenceID),
	}
	if filter.DomainID != "" || filter.WalletID != "" || len(filter.WalletIDs) > 0 {
		if err := s.authorizeFilter(ctx, creatorID, &filter); err != nil {
			return nil, err
		}
		positions, err := s.store.FindAllByFilter(ctx, filter)
		if err != nil {
			return nil, err
		}
		for _, p := range positions {
			addID(p.ID)
		}
	}

	if len(ids) == 0 && len(in.PositionIDs) == 0 && filter.DomainID == "" && filter.WalletID == "" && len(filter.WalletIDs) == 0 {
		return nil, fmt.Errorf("%w: provide position_ids, wallet_id, wallet_ids, or domain_id", models.ErrValidation)
	}
	return ids, nil
}

func (s *Service) authorizeFilter(ctx context.Context, creatorID string, filter *posrepo.PositionFilter) error {
	if strings.TrimSpace(filter.DomainID) != "" {
		dom, err := s.domains.FindByID(ctx, filter.DomainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		return nil
	}
	if strings.TrimSpace(filter.WalletID) != "" {
		wal, err := s.wallets.FindByID(ctx, filter.WalletID)
		if err != nil {
			return err
		}
		dom, err := s.domains.FindByID(ctx, wal.DomainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: wallet belongs to another creator's domain", models.ErrForbidden)
		}
		filter.DomainID = dom.ID
		return nil
	}
	if len(filter.WalletIDs) > 0 {
		for _, wid := range filter.WalletIDs {
			wal, err := s.wallets.FindByID(ctx, wid)
			if err != nil {
				return err
			}
			dom, err := s.domains.FindByID(ctx, wal.DomainID)
			if err != nil {
				return err
			}
			if dom.CreatorID != creatorID {
				return fmt.Errorf("%w: wallet %s belongs to another creator's domain", models.ErrForbidden, wid)
			}
		}
		return nil
	}
	return fmt.Errorf("%w: domain_id or wallet_id is required", models.ErrValidation)
}
