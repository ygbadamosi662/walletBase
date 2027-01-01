package value_unit

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
)

var codeRegex = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{0,31}$`)

// CreateInput defines parameters for creating a recognised materialistic ValueUnit.
type CreateInput struct {
	Code     string                   `json:"code"`
	Name     string                   `json:"name"`
	Category models.ValueUnitCategory `json:"category"`
	Symbol   string                   `json:"symbol"`
	Decimals int                      `json:"decimals"`
}

// Service manages platform-recognised materialistic value units.
type Service struct {
	store vurepo.ValueUnitStore
	txMgr repositories.TxManager
	audit *audit.Service
}

// NewService creates a new value_unit Service.
func NewService(store vurepo.ValueUnitStore, txMgr repositories.TxManager, auditSvc *audit.Service) *Service {
	return &Service{
		store: store,
		txMgr: txMgr,
		audit: auditSvc,
	}
}

// Create registers a new recognised materialistic ValueUnit.
func (s *Service) Create(ctx context.Context, actorID string, in CreateInput) (*models.ValueUnit, error) {
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	symbol := strings.TrimSpace(in.Symbol)

	verrs := &models.ValidationErrors{}
	if !codeRegex.MatchString(code) {
		verrs.Add("code", "invalid", "code must be 1-32 uppercase alphanumeric characters (or _ / -)")
	}
	if name == "" {
		verrs.Add("name", "required", "name is required")
	}
	if !in.Category.IsValid() {
		verrs.Add("category", "invalid", "category must be one of: fiat, crypto, commodity, other")
	}
	if in.Decimals < 0 || in.Decimals > 36 {
		verrs.Add("decimals", "invalid", "decimals must be between 0 and 36")
	}
	if verrs.HasErrors() {
		return nil, verrs
	}

	var created *models.ValueUnit
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		vu, err := s.store.Save(txCtx, vurepo.SaveValueUnitDTO{
			ID:       uuid.NewString(),
			Code:     code,
			Name:     name,
			Category: in.Category,
			Symbol:   symbol,
			Decimals: in.Decimals,
			Status:   models.ValueUnitStatusActive,
		})
		if err != nil {
			return err
		}
		created = vu
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				ResourceType: "value_unit",
				ResourceID:   &vu.ID,
				Operation:    "value_unit.created",
				ActorType:    "platform_admin",
				ActorID:      actorID,
				Metadata:     map[string]any{"code": vu.Code, "category": vu.Category},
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

// GetByID retrieves a ValueUnit by ID.
func (s *Service) GetByID(ctx context.Context, id string) (*models.ValueUnit, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: value_unit_id is required", models.ErrValidation)
	}
	return s.store.FindByID(ctx, id)
}

// GetByCode retrieves a ValueUnit by its code.
func (s *Service) GetByCode(ctx context.Context, code string) (*models.ValueUnit, error) {
	if strings.TrimSpace(code) == "" {
		return nil, fmt.Errorf("%w: code is required", models.ErrValidation)
	}
	return s.store.FindByCode(ctx, code)
}

// List retrieves ValueUnits matching the filter.
func (s *Service) List(ctx context.Context, filter vurepo.ValueUnitFilter) (*repositories.PaginationDTO[*models.ValueUnit], error) {
	return s.store.FindByFilter(ctx, filter)
}

// Activate transitions an inactive ValueUnit back to active.
func (s *Service) Activate(ctx context.Context, actorID, id string) (*models.ValueUnit, error) {
	return s.transitionStatus(ctx, actorID, id, models.ValueUnitStatusActive, "value_unit.activated")
}

// Deactivate temporarily deactivates an active ValueUnit.
func (s *Service) Deactivate(ctx context.Context, actorID, id string) (*models.ValueUnit, error) {
	return s.transitionStatus(ctx, actorID, id, models.ValueUnitStatusInactive, "value_unit.deactivated")
}

// Retire permanently retires a ValueUnit.
func (s *Service) Retire(ctx context.Context, actorID, id string) (*models.ValueUnit, error) {
	return s.transitionStatus(ctx, actorID, id, models.ValueUnitStatusRetired, "value_unit.retired")
}

func (s *Service) transitionStatus(ctx context.Context, actorID, id string, target models.ValueUnitStatus, op string) (*models.ValueUnit, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: value_unit_id is required", models.ErrValidation)
	}

	var updated *models.ValueUnit
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		vu, err := s.store.FindByID(txCtx, id)
		if err != nil {
			return err
		}
		if vu.Status == models.ValueUnitStatusRetired {
			return fmt.Errorf("%w: retired value unit cannot change status", models.ErrConflict)
		}
		if vu.Status == target {
			updated = vu
			return nil
		}

		res, err := s.store.UpdateStatus(txCtx, id, target)
		if err != nil {
			return err
		}
		updated = res

		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				ResourceType: "value_unit",
				ResourceID:   &res.ID,
				Operation:    op,
				ActorType:    "platform_admin",
				ActorID:      actorID,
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
