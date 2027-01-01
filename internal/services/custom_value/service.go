package custom_value

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

var codeRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// CreateInput defines parameters for creating a CustomValue and its immutable valuation contract.
type CreateInput struct {
	Code               string `json:"code"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	BackingValueUnitID string `json:"backing_value_unit_id"`
	BackingAmount      string `json:"backing_amount"`
}

// UpdateInput defines descriptive fields that may be updated on an existing CustomValue.
type UpdateInput struct {
	CustomValueID string `json:"custom_value_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
}

// Service manages user-created CustomValues and their valuation contracts.
type Service struct {
	store      cvrepo.CustomValueStore
	valueUnits vurepo.ValueUnitStore
	domains    domrepo.DomainStore
	wallets    walletrepo.WalletStore
	txMgr      repositories.TxManager
	audit      *audit.Service
}

// NewService creates a new custom_value Service.
func NewService(
	store cvrepo.CustomValueStore,
	valueUnits vurepo.ValueUnitStore,
	domains domrepo.DomainStore,
	wallets walletrepo.WalletStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:      store,
		valueUnits: valueUnits,
		domains:    domains,
		wallets:    wallets,
		txMgr:      txMgr,
		audit:      auditSvc,
	}
}

// Create establishes a new CustomValue with an immutable backing ValueUnit and BackingAmount.
func (s *Service) Create(ctx context.Context, creatorID string, in CreateInput) (*models.CustomValue, error) {
	code := strings.TrimSpace(in.Code)
	name := strings.TrimSpace(in.Name)
	backingID := strings.TrimSpace(in.BackingValueUnitID)
	rawAmount := strings.TrimSpace(in.BackingAmount)

	verrs := &models.ValidationErrors{}
	if !codeRegex.MatchString(code) {
		verrs.Add("code", "invalid", "code must be 1-64 alphanumeric characters (or _ / -)")
	}
	if name == "" {
		verrs.Add("name", "required", "name is required")
	}
	if backingID == "" {
		verrs.Add("backing_value_unit_id", "required", "backing_value_unit_id is required")
	}
	amount, parseErr := decimal.NewFromString(rawAmount)
	if rawAmount == "" || parseErr != nil || !amount.GreaterThan(decimal.Zero) {
		verrs.Add("backing_amount", "invalid", "backing_amount must be a strictly positive decimal")
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		vu, err := s.valueUnits.FindByID(txCtx, backingID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: backing value unit not found", models.ErrValidation)
			}
			return err
		}
		if vu.Status != models.ValueUnitStatusActive {
			return fmt.Errorf("%w: backing value unit is not active", models.ErrConflict)
		}

		cv, err := s.store.Save(txCtx, cvrepo.SaveCustomValueDTO{
			ID:                 uuid.NewString(),
			CreatorID:          creatorID,
			Code:               code,
			Name:               name,
			Description:        strings.TrimSpace(in.Description),
			BackingValueUnitID: vu.ID,
			BackingAmount:      amount,
			Status:             models.CustomValueStatusActive,
		})
		if err != nil {
			return err
		}
		created = cv

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.created",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata: map[string]any{
					"code":                  cv.Code,
					"backing_value_unit_id": cv.BackingValueUnitID,
					"backing_amount":        cv.BackingAmount.String(),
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

// Get retrieves a CustomValue owned by creatorID.
func (s *Service) Get(ctx context.Context, creatorID, customValueID string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}
	cv, err := s.store.FindByID(ctx, customValueID)
	if err != nil {
		return nil, err
	}
	if cv.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
	}
	return cv, nil
}

// List retrieves CustomValues owned by creatorID.
func (s *Service) List(ctx context.Context, creatorID string, status *models.CustomValueStatus, page, size int) (*repositories.PaginationDTO[*models.CustomValue], error) {
	return s.store.FindByFilter(ctx, cvrepo.CustomValueFilter{
		CreatorID: creatorID,
		Status:    status,
		Page:      page,
		Size:      size,
	})
}

// Update modifies descriptive metadata (name, description) of a CustomValue.
// Backing unit and backing amount are immutable and cannot be modified.
func (s *Service) Update(ctx context.Context, creatorID string, in UpdateInput) (*models.CustomValue, error) {
	name := strings.TrimSpace(in.Name)
	if strings.TrimSpace(in.CustomValueID) == "" || name == "" {
		return nil, fmt.Errorf("%w: custom_value_id and name are required", models.ErrValidation)
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, in.CustomValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status == models.CustomValueStatusRetired {
			return fmt.Errorf("%w: retired custom value cannot be updated", models.ErrConflict)
		}

		if err := s.store.Update(txCtx, cvrepo.SaveCustomValueDTO{
			ID:          cv.ID,
			Name:        name,
			Description: strings.TrimSpace(in.Description),
		}); err != nil {
			return err
		}
		refetched, err := s.store.FindByID(txCtx, cv.ID)
		if err != nil {
			return err
		}
		updated = refetched

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.updated",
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

// Deactivate temporarily deactivates an active CustomValue.
func (s *Service) Deactivate(ctx context.Context, creatorID, customValueID string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, customValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: only active custom value can be deactivated", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, cv.ID, models.CustomValueStatusInactive, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.deactivated",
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

// Reactivate reactivates a temporarily inactive CustomValue.
func (s *Service) Reactivate(ctx context.Context, creatorID, customValueID string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, customValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status != models.CustomValueStatusInactive {
			return fmt.Errorf("%w: only inactive custom value can be reactivated", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, cv.ID, models.CustomValueStatusActive, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.reactivated",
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

// Invalidate marks a CustomValue as invalid and atomically invalidates its associated Domain.
func (s *Service) Invalidate(ctx context.Context, creatorID, customValueID, reason string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "economic foundation failure"
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, customValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status == models.CustomValueStatusRetired {
			return fmt.Errorf("%w: retired custom value cannot be invalidated", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, cv.ID, models.CustomValueStatusInvalid, reason)
		if err != nil {
			return err
		}
		updated = res

		// Atomically invalidate the associated domain if it exists and is not retired.
		dom, domErr := s.domains.FindByCustomValueID(txCtx, cv.ID)
		if domErr != nil && !errors.Is(domErr, models.ErrNotFound) {
			return domErr
		}
		if dom != nil && dom.Status != models.DomainStatusRetired {
			if _, err := s.domains.UpdateStatus(txCtx, dom.ID, models.DomainStatusInvalid, reason); err != nil {
				return fmt.Errorf("propagate invalidation to domain: %w", err)
			}
		}

		if s.audit != nil {
			var domID *string
			if dom != nil {
				domID = &dom.ID
			}
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     domID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.invalidated",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata:     map[string]any{"reason": reason},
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

// RestoreValidity restores an invalid CustomValue to active and atomically restores
// its associated invalid Domain to active, preserving original identities.
func (s *Service) RestoreValidity(ctx context.Context, creatorID, customValueID string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, customValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status != models.CustomValueStatusInvalid {
			return fmt.Errorf("%w: only invalid custom value can have validity restored", models.ErrConflict)
		}

		res, err := s.store.UpdateStatus(txCtx, cv.ID, models.CustomValueStatusActive, "")
		if err != nil {
			return err
		}
		updated = res

		dom, domErr := s.domains.FindByCustomValueID(txCtx, cv.ID)
		if domErr != nil && !errors.Is(domErr, models.ErrNotFound) {
			return domErr
		}
		if dom != nil && dom.Status == models.DomainStatusInvalid {
			if _, err := s.domains.UpdateStatus(txCtx, dom.ID, models.DomainStatusActive, ""); err != nil {
				return fmt.Errorf("restore associated domain validity: %w", err)
			}
		}

		if s.audit != nil {
			var domID *string
			if dom != nil {
				domID = &dom.ID
			}
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     domID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.validity_restored",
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

// Retire permanently retires a CustomValue when its associated domain's aggregate wallet balance is zero.
func (s *Service) Retire(ctx context.Context, creatorID, customValueID string) (*models.CustomValue, error) {
	if strings.TrimSpace(customValueID) == "" {
		return nil, fmt.Errorf("%w: custom_value_id is required", models.ErrValidation)
	}

	var updated *models.CustomValue
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		cv, err := s.store.FindByID(txCtx, customValueID)
		if err != nil {
			return err
		}
		if cv.CreatorID != creatorID {
			return fmt.Errorf("%w: custom value does not belong to creator", models.ErrForbidden)
		}
		if cv.Status == models.CustomValueStatusRetired {
			return fmt.Errorf("%w: custom value is already retired", models.ErrConflict)
		}

		dom, domErr := s.domains.FindByCustomValueID(txCtx, cv.ID)
		if domErr != nil && !errors.Is(domErr, models.ErrNotFound) {
			return domErr
		}
		if dom != nil {
			aggBal, err := s.wallets.GetDomainAggregateBalance(txCtx, dom.ID)
			if err != nil {
				return fmt.Errorf("check domain aggregate balance: %w", err)
			}
			if !aggBal.IsZero() {
				return fmt.Errorf("%w: cannot retire custom value while associated domain has non-zero aggregate wallet balance", models.ErrConflict)
			}
		}

		res, err := s.store.UpdateStatus(txCtx, cv.ID, models.CustomValueStatusRetired, "")
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				ResourceType: "custom_value",
				ResourceID:   &cv.ID,
				Operation:    "custom_value.retired",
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
