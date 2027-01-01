package localization

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	locrepo "wallet-base/internal/storage/repositories/localization"
	posrepo "wallet-base/internal/storage/repositories/position"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// ProposeIntegrationInput defines parameters for creating a proposed LocalizationIntegration.
type ProposeIntegrationInput struct {
	DomainAID         string                  `json:"domain_a_id"`
	DomainBID         string                  `json:"domain_b_id"`
	ProposingDomainID string                  `json:"proposing_domain_id"`
	OnboardID         string                  `json:"onboard_id"`
	AllowAToB         bool                    `json:"allow_a_to_b"`
	AllowBToA         bool                    `json:"allow_b_to_a"`
	Terms             models.IntegrationTerms `json:"terms"`
	SaveAsDraft       bool                    `json:"save_as_draft"`
}

// PurchasePositionInput defines parameters for purchasing a postpaid Position under a LocalizationIntegration.
type PurchasePositionInput struct {
	IntegrationID      string                       `json:"integration_id"`
	PurchasingDomainID string                       `json:"purchasing_domain_id"`
	SellingDomainID    string                       `json:"selling_domain_id"`
	Arrangement        models.PurchasingArrangement `json:"arrangement"`
	Quantity           string                       `json:"quantity"`
	Reference          *models.TypedReference       `json:"reference,omitempty"`
}

// OnboardWalletFilter defines expressive criteria for onboarding active individual wallets in a domain.
type OnboardWalletFilter struct {
	OwnerIDs      []string         `json:"owner_ids,omitempty"`
	MinBalance    *decimal.Decimal `json:"min_balance,omitempty"`
	MaxBalance    *decimal.Decimal `json:"max_balance,omitempty"`
	CreatedAfter  *time.Time       `json:"created_after,omitempty"`
	CreatedBefore *time.Time       `json:"created_before,omitempty"`
	UpdatedAfter  *time.Time       `json:"updated_after,omitempty"`
	UpdatedBefore *time.Time       `json:"updated_before,omitempty"`
}

// Service manages Localization integrations, onboards, integrated wallets, and purchasing rules.
type Service struct {
	store        locrepo.LocalizationStore
	domains      domrepo.DomainStore
	customValues cvrepo.CustomValueStore
	wallets      walletrepo.WalletStore
	positions    posrepo.PositionStore
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new localization Service.
func NewService(
	store locrepo.LocalizationStore,
	domains domrepo.DomainStore,
	customValues cvrepo.CustomValueStore,
	wallets walletrepo.WalletStore,
	positions posrepo.PositionStore,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:        store,
		domains:      domains,
		customValues: customValues,
		wallets:      wallets,
		positions:    positions,
		txMgr:        txMgr,
		audit:        auditSvc,
	}
}

// --- Onboard Operations ---

// CreateOnboard creates a LocalizationOnboard owned by domainID.
func (s *Service) CreateOnboard(ctx context.Context, creatorID, domainID, name, description string) (*models.LocalizationOnboard, error) {
	domainID = strings.TrimSpace(domainID)
	name = strings.TrimSpace(name)
	if domainID == "" || name == "" {
		return nil, fmt.Errorf("%w: domain_id and name are required", models.ErrValidation)
	}

	var created *models.LocalizationOnboard
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.requireDomainOwner(txCtx, creatorID, domainID)
		if err != nil {
			return err
		}
		ob, err := s.store.SaveOnboard(txCtx, &models.LocalizationOnboard{
			ID:          uuid.NewString(),
			DomainID:    dom.ID,
			Name:        name,
			Description: strings.TrimSpace(description),
		})
		if err != nil {
			return err
		}
		created = ob
		return nil
	})
	return created, err
}

// GetOnboard retrieves a LocalizationOnboard owned by creatorID.
func (s *Service) GetOnboard(ctx context.Context, creatorID, onboardID string) (*models.LocalizationOnboard, error) {
	if strings.TrimSpace(onboardID) == "" {
		return nil, fmt.Errorf("%w: onboard_id is required", models.ErrValidation)
	}
	ob, err := s.store.FindOnboardByID(ctx, onboardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requireDomainOwner(ctx, creatorID, ob.DomainID); err != nil {
		return nil, err
	}
	return ob, nil
}

// ListOnboards lists LocalizationOnboards belonging to domainID.
func (s *Service) ListOnboards(ctx context.Context, creatorID, domainID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboard], error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	return s.store.ListOnboardsByDomain(ctx, domainID, page, size)
}

// AddOnboardMembers adds one or more individual wallet holders to a LocalizationOnboard.
func (s *Service) AddOnboardMembers(ctx context.Context, creatorID, onboardID string, walletIDs []string) ([]models.LocalizationOnboardMember, error) {
	if strings.TrimSpace(onboardID) == "" || len(walletIDs) == 0 {
		return nil, fmt.Errorf("%w: onboard_id and wallet_ids are required", models.ErrValidation)
	}

	var added []models.LocalizationOnboardMember
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ob, err := s.store.FindOnboardByID(txCtx, onboardID)
		if err != nil {
			return err
		}
		if _, err := s.requireDomainOwner(txCtx, creatorID, ob.DomainID); err != nil {
			return err
		}

		for _, wid := range walletIDs {
			wid = strings.TrimSpace(wid)
			if wid == "" {
				return fmt.Errorf("%w: wallet_id cannot be empty", models.ErrValidation)
			}
			wal, err := s.wallets.FindByID(txCtx, wid)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					return fmt.Errorf("%w: wallet %s not found", models.ErrValidation, wid)
				}
				return err
			}
			if wal.DomainID != ob.DomainID {
				return fmt.Errorf("%w: wallet %s does not belong to onboard domain", models.ErrConflict, wid)
			}
			if wal.OwnerType != models.WalletOwnerTypeIndividual {
				return fmt.Errorf("%w: onboard members must be individual-owned wallets", models.ErrValidation)
			}
			if wal.Status == models.WalletStatusClosed {
				return fmt.Errorf("%w: cannot onboard a closed wallet", models.ErrConflict)
			}

			m, err := s.store.AddOnboardMember(txCtx, &models.LocalizationOnboardMember{
				ID:        uuid.NewString(),
				OnboardID: ob.ID,
				WalletID:  wal.ID,
				HolderID:  wal.OwnerID,
			})
			if err != nil {
				return err
			}
			added = append(added, *m)
		}
		return nil
	})
	return added, err
}

// BulkAddOnboardMembersByFilter queries active individual-owned wallets in the onboard's
// domain matching the expressive filter (balance range, created_at/updated_at period, owner_ids)
// and onboards every matching wallet.
func (s *Service) BulkAddOnboardMembersByFilter(ctx context.Context, creatorID, onboardID string, filter OnboardWalletFilter) ([]models.LocalizationOnboardMember, error) {
	if strings.TrimSpace(onboardID) == "" {
		return nil, fmt.Errorf("%w: onboard_id is required", models.ErrValidation)
	}
	if filter.MinBalance != nil && filter.MaxBalance != nil && filter.MinBalance.GreaterThan(*filter.MaxBalance) {
		return nil, fmt.Errorf("%w: min_balance cannot exceed max_balance", models.ErrValidation)
	}
	if filter.CreatedAfter != nil && filter.CreatedBefore != nil && filter.CreatedAfter.After(*filter.CreatedBefore) {
		return nil, fmt.Errorf("%w: created_after cannot be after created_before", models.ErrValidation)
	}
	if filter.UpdatedAfter != nil && filter.UpdatedBefore != nil && filter.UpdatedAfter.After(*filter.UpdatedBefore) {
		return nil, fmt.Errorf("%w: updated_after cannot be after updated_before", models.ErrValidation)
	}

	var added []models.LocalizationOnboardMember
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ob, err := s.store.FindOnboardByID(txCtx, onboardID)
		if err != nil {
			return err
		}
		if _, err := s.requireDomainOwner(txCtx, creatorID, ob.DomainID); err != nil {
			return err
		}

		indType := models.WalletOwnerTypeIndividual
		activeStatus := models.WalletStatusActive
		page := 1
		for {
			res, err := s.wallets.FindByFilter(txCtx, walletrepo.WalletFilter{
				DomainID:      ob.DomainID,
				OwnerType:     &indType,
				OwnerIDs:      filter.OwnerIDs,
				Status:        &activeStatus,
				MinBalance:    filter.MinBalance,
				MaxBalance:    filter.MaxBalance,
				CreatedAfter:  filter.CreatedAfter,
				CreatedBefore: filter.CreatedBefore,
				UpdatedAfter:  filter.UpdatedAfter,
				UpdatedBefore: filter.UpdatedBefore,
				Page:          page,
				Size:          100,
			})
			if err != nil {
				return err
			}
			for _, wal := range res.Items {
				m, err := s.store.AddOnboardMember(txCtx, &models.LocalizationOnboardMember{
					ID:        uuid.NewString(),
					OnboardID: ob.ID,
					WalletID:  wal.ID,
					HolderID:  wal.OwnerID,
				})
				if err != nil {
					return err
				}
				added = append(added, *m)
			}
			if page >= res.Meta.TotalPages || len(res.Items) == 0 {
				break
			}
			page++
		}
		return nil
	})
	return added, err
}

// RemoveOnboardMembers removes one or more wallet holders from a LocalizationOnboard.
func (s *Service) RemoveOnboardMembers(ctx context.Context, creatorID, onboardID string, walletIDs []string) error {
	if strings.TrimSpace(onboardID) == "" || len(walletIDs) == 0 {
		return fmt.Errorf("%w: onboard_id and wallet_ids are required", models.ErrValidation)
	}

	return s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ob, err := s.store.FindOnboardByID(txCtx, onboardID)
		if err != nil {
			return err
		}
		if _, err := s.requireDomainOwner(txCtx, creatorID, ob.DomainID); err != nil {
			return err
		}
		for _, wid := range walletIDs {
			if err := s.store.RemoveOnboardMember(txCtx, ob.ID, strings.TrimSpace(wid)); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListOnboardMembers retrieves and filters onboard members.
func (s *Service) ListOnboardMembers(ctx context.Context, creatorID, onboardID, holderID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboardMember], error) {
	ob, err := s.store.FindOnboardByID(ctx, onboardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requireDomainOwner(ctx, creatorID, ob.DomainID); err != nil {
		return nil, err
	}
	return s.store.ListOnboardMembers(ctx, ob.ID, holderID, page, size)
}

// --- Integration Creation & Bilateral Acceptance ---

// ProposeIntegration creates a new LocalizationIntegration in draft or pending_acceptance state.
func (s *Service) ProposeIntegration(ctx context.Context, creatorID string, in ProposeIntegrationInput) (*models.LocalizationIntegration, error) {
	domA := strings.TrimSpace(in.DomainAID)
	domB := strings.TrimSpace(in.DomainBID)
	propDom := strings.TrimSpace(in.ProposingDomainID)
	onboardID := strings.TrimSpace(in.OnboardID)

	if domA == "" || domB == "" || onboardID == "" {
		return nil, fmt.Errorf("%w: domain_a_id, domain_b_id, and onboard_id are required", models.ErrValidation)
	}
	if domA == domB {
		return nil, fmt.Errorf("%w: cannot integrate a domain with itself", models.ErrValidation)
	}
	if propDom == "" {
		propDom = domA
	}
	if propDom != domA && propDom != domB {
		return nil, fmt.Errorf("%w: proposing_domain_id must be domain_a_id or domain_b_id", models.ErrValidation)
	}
	if !in.AllowAToB && !in.AllowBToA {
		return nil, fmt.Errorf("%w: at least one purchasing direction must be enabled", models.ErrValidation)
	}
	if err := validateTerms(in.Terms); err != nil {
		return nil, err
	}

	var created *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if _, err := s.requireDomainOwner(txCtx, creatorID, propDom); err != nil {
			return err
		}
		dA, err := s.domains.FindByID(txCtx, domA)
		if err != nil {
			return err
		}
		dB, err := s.domains.FindByID(txCtx, domB)
		if err != nil {
			return err
		}
		if dA.Status != models.DomainStatusActive || dB.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: both domains must be active to establish a localization integration", models.ErrConflict)
		}

		ob, err := s.store.FindOnboardByID(txCtx, onboardID)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return fmt.Errorf("%w: onboard not found", models.ErrValidation)
			}
			return err
		}
		if ob.DomainID != domA && ob.DomainID != domB {
			return fmt.Errorf("%w: onboard must belong to one of the participating domains", models.ErrConflict)
		}

		status := models.LocalizationStatusPendingAcceptance
		accA := propDom == domA
		accB := propDom == domB
		if in.SaveAsDraft {
			status = models.LocalizationStatusDraft
			accA = false
			accB = false
		}

		integ, err := s.store.Save(txCtx, locrepo.SaveIntegrationDTO{
			ID:          uuid.NewString(),
			DomainAID:   domA,
			DomainBID:   domB,
			OnboardID:   ob.ID,
			AllowAToB:   in.AllowAToB,
			AllowBToA:   in.AllowBToA,
			Terms:       in.Terms,
			Status:      status,
			AcceptedByA: accA,
			AcceptedByB: accB,
		})
		if err != nil {
			return err
		}
		created = integ
		return nil
	})
	return created, err
}

// AcceptIntegration records bilateral acceptance by a participating domain.
// The integration becomes effective only when both Domain A and Domain B have accepted.
func (s *Service) AcceptIntegration(ctx context.Context, creatorID, integrationID, acceptingDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, side, err := s.requireParticipant(txCtx, creatorID, integrationID, acceptingDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusDraft && integ.Status != models.LocalizationStatusPendingAcceptance {
			return fmt.Errorf("%w: integration cannot be accepted in status %s", models.ErrConflict, integ.Status)
		}

		now := time.Now().UTC()
		if side == "A" {
			integ.AcceptedByA = true
			integ.AcceptedAAt = &now
		} else {
			integ.AcceptedByB = true
			integ.AcceptedBAt = &now
		}

		if integ.AcceptedByA && integ.AcceptedByB {
			integ.Status = models.LocalizationStatusEffective
		} else {
			integ.Status = models.LocalizationStatusPendingAcceptance
		}

		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// GetIntegration retrieves a LocalizationIntegration visible to one of its participating domain owners.
func (s *Service) GetIntegration(ctx context.Context, creatorID, integrationID string) (*models.LocalizationIntegration, error) {
	if strings.TrimSpace(integrationID) == "" {
		return nil, fmt.Errorf("%w: integration_id is required", models.ErrValidation)
	}
	integ, err := s.store.FindByID(ctx, integrationID)
	if err != nil {
		return nil, err
	}
	dA, errA := s.domains.FindByID(ctx, integ.DomainAID)
	dB, errB := s.domains.FindByID(ctx, integ.DomainBID)
	if (errA == nil && dA.CreatorID == creatorID) || (errB == nil && dB.CreatorID == creatorID) {
		return integ, nil
	}
	return nil, fmt.Errorf("%w: integration does not belong to creator's domains", models.ErrForbidden)
}

// ListIntegrations lists integrations involving domainID.
func (s *Service) ListIntegrations(ctx context.Context, creatorID, domainID string, status *models.LocalizationStatus, page, size int) (*repositories.PaginationDTO[*models.LocalizationIntegration], error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	return s.store.FindByFilter(ctx, locrepo.IntegrationFilter{
		DomainID: domainID,
		Status:   status,
		Page:     page,
		Size:     size,
	})
}

// --- Commercial Amendments ---

// ProposeAmendment proposes new commercial terms requiring acceptance by both domains.
func (s *Service) ProposeAmendment(ctx context.Context, creatorID, integrationID, proposingDomainID string, terms models.IntegrationTerms) (*models.LocalizationAmendment, error) {
	if err := validateTerms(terms); err != nil {
		return nil, err
	}
	var created *models.LocalizationAmendment
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, side, err := s.requireParticipant(txCtx, creatorID, integrationID, proposingDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: amendments only permitted on effective or suspended integrations", models.ErrConflict)
		}

		am, err := s.store.SaveAmendment(txCtx, &models.LocalizationAmendment{
			ID:                 uuid.NewString(),
			IntegrationID:      integ.ID,
			ProposedByDomainID: proposingDomainID,
			Terms:              terms,
			AcceptedByA:        side == "A",
			AcceptedByB:        side == "B",
			Status:             models.AmendmentStatusPending,
		})
		if err != nil {
			return err
		}
		created = am
		return nil
	})
	return created, err
}

// AcceptAmendment records acceptance of a pending commercial amendment and applies terms once both agree.
func (s *Service) AcceptAmendment(ctx context.Context, creatorID, amendmentID, acceptingDomainID string) (*models.LocalizationAmendment, error) {
	var updated *models.LocalizationAmendment
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		am, err := s.store.FindAmendmentByID(txCtx, amendmentID)
		if err != nil {
			return err
		}
		if am.Status != models.AmendmentStatusPending {
			return fmt.Errorf("%w: amendment is no longer pending", models.ErrConflict)
		}
		integ, side, err := s.requireParticipant(txCtx, creatorID, am.IntegrationID, acceptingDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: integration is not in an amendable state", models.ErrConflict)
		}

		if side == "A" {
			am.AcceptedByA = true
		} else {
			am.AcceptedByB = true
		}
		if am.AcceptedByA && am.AcceptedByB {
			am.Status = models.AmendmentStatusAccepted
			integ.Terms = am.Terms
			if _, err := s.store.UpdateIntegration(txCtx, integ); err != nil {
				return err
			}
		}

		res, err := s.store.UpdateAmendment(txCtx, am)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// RejectAmendment rejects a pending commercial amendment.
func (s *Service) RejectAmendment(ctx context.Context, creatorID, amendmentID, rejectingDomainID string) (*models.LocalizationAmendment, error) {
	var updated *models.LocalizationAmendment
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		am, err := s.store.FindAmendmentByID(txCtx, amendmentID)
		if err != nil {
			return err
		}
		if am.Status != models.AmendmentStatusPending {
			return fmt.Errorf("%w: amendment is no longer pending", models.ErrConflict)
		}
		if _, _, err := s.requireParticipant(txCtx, creatorID, am.IntegrationID, rejectingDomainID); err != nil {
			return err
		}
		am.Status = models.AmendmentStatusRejected
		res, err := s.store.UpdateAmendment(txCtx, am)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// --- Operational Controls, Onboard Replacement, Termination & Completion ---

// ChangeDirections updates enabled purchasing directions for future Position purchases.
func (s *Service) ChangeDirections(ctx context.Context, creatorID, integrationID, actorDomainID string, allowAToB, allowBToA bool) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, _, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: cannot change directions in status %s", models.ErrConflict, integ.Status)
		}
		integ.AllowAToB = allowAToB
		integ.AllowBToA = allowBToA
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// ReplaceIntegrationOnboard replaces the LocalizationOnboard associated with an integration.
// Allowed during effective, suspended, and terminated_settling states.
func (s *Service) ReplaceIntegrationOnboard(ctx context.Context, creatorID, integrationID, actorDomainID, onboardID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, _, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status == models.LocalizationStatusCompleted {
			return fmt.Errorf("%w: cannot replace onboard on completed integration", models.ErrConflict)
		}
		ob, err := s.store.FindOnboardByID(txCtx, onboardID)
		if err != nil {
			return err
		}
		if ob.DomainID != integ.DomainAID && ob.DomainID != integ.DomainBID {
			return fmt.Errorf("%w: onboard must belong to a participating domain", models.ErrConflict)
		}
		integ.OnboardID = ob.ID
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// Suspend pauses new Localization activity in both directions.
func (s *Service) Suspend(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, _, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective {
			return fmt.Errorf("%w: only effective integrations can be suspended", models.ErrConflict)
		}
		integ.Status = models.LocalizationStatusSuspended
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// Reactivate restores a suspended integration back to effective.
func (s *Service) Reactivate(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, _, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: only suspended integrations can be reactivated", models.ErrConflict)
		}
		now := time.Now().UTC()
		integ.Status = models.LocalizationStatusEffective
		integ.LastReactivatedAt = &now
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// ProposeTermination records one domain's request to terminate the integration.
func (s *Service) ProposeTermination(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, side, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: cannot propose termination in status %s", models.ErrConflict, integ.Status)
		}
		hasDebt, err := s.store.HasUnsettledPostpaidPurchases(txCtx, integ.ID)
		if err != nil {
			return err
		}
		if hasDebt {
			return fmt.Errorf("%w: cannot terminate integration with unsettled postpaid position obligations", models.ErrConflict)
		}
		if side == "A" {
			integ.TerminationProposedByA = true
		} else {
			integ.TerminationProposedByB = true
		}
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// AcceptTermination completes bilateral termination, transitioning to terminated_settling
// provided no unsettled postpaid Position obligations exist.
func (s *Service) AcceptTermination(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, side, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusSuspended {
			return fmt.Errorf("%w: cannot accept termination in status %s", models.ErrConflict, integ.Status)
		}
		hasDebt, err := s.store.HasUnsettledPostpaidPurchases(txCtx, integ.ID)
		if err != nil {
			return err
		}
		if hasDebt {
			return fmt.Errorf("%w: cannot terminate integration with unsettled postpaid position obligations", models.ErrConflict)
		}
		if side == "A" {
			integ.TerminationProposedByA = true
		} else {
			integ.TerminationProposedByB = true
		}
		if !integ.TerminationProposedByA || !integ.TerminationProposedByB {
			return fmt.Errorf("%w: termination requires acceptance by both participating domains", models.ErrConflict)
		}

		now := time.Now().UTC()
		integ.Status = models.LocalizationStatusTerminatedSettling
		integ.TerminatedAt = &now
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// Complete marks a terminated_settling integration as completed once both integrated wallet balances are zero.
func (s *Service) Complete(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error) {
	var updated *models.LocalizationIntegration
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, _, err := s.requireParticipant(txCtx, creatorID, integrationID, actorDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusTerminatedSettling {
			return fmt.Errorf("%w: only terminated_settling integrations can be completed", models.ErrConflict)
		}

		for _, pair := range [][2]string{{integ.DomainBID, integ.DomainAID}, {integ.DomainAID, integ.DomainBID}} {
			w, wErr := s.wallets.FindByOwner(txCtx, pair[1], models.WalletOwnerTypeDomain, pair[0])
			if wErr != nil {
				if errors.Is(wErr, models.ErrNotFound) {
					continue
				}
				return wErr
			}
			bal, bErr := s.wallets.GetWalletBalance(txCtx, w.ID)
			if bErr != nil {
				return bErr
			}
			if !bal.IsZero() {
				return fmt.Errorf("%w: integrated wallet %s still has non-zero balance %s", models.ErrConflict, w.ID, bal.String())
			}
		}

		now := time.Now().UTC()
		integ.Status = models.LocalizationStatusCompleted
		integ.CompletedAt = &now
		res, err := s.store.UpdateIntegration(txCtx, integ)
		if err != nil {
			return err
		}
		updated = res
		return nil
	})
	return updated, err
}

// --- Integrated Wallets & Purchasing Configuration & Position Purchasing ---

// EstablishOrGetIntegratedWallet returns the purchasing domain's domain-owned wallet inside sellingDomainID,
// creating it if it does not already exist (without duplicating).
func (s *Service) EstablishOrGetIntegratedWallet(ctx context.Context, creatorID, integrationID, purchasingDomainID, sellingDomainID string) (*models.Wallet, error) {
	var wal *models.Wallet
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		integ, dirTerms, allowed, err := s.resolveDirection(txCtx, integrationID, purchasingDomainID, sellingDomainID)
		if err != nil {
			return err
		}
		_ = dirTerms
		if _, err := s.requireDomainOwner(txCtx, creatorID, purchasingDomainID); err != nil {
			if _, errSell := s.requireDomainOwner(txCtx, creatorID, sellingDomainID); errSell != nil {
				return err
			}
		}
		if integ.Status == models.LocalizationStatusCompleted {
			return fmt.Errorf("%w: integration is completed", models.ErrConflict)
		}
		if !allowed && integ.Status != models.LocalizationStatusTerminatedSettling {
			return fmt.Errorf("%w: purchasing direction is not enabled", models.ErrConflict)
		}

		existing, err := s.wallets.FindByOwner(txCtx, sellingDomainID, models.WalletOwnerTypeDomain, purchasingDomainID)
		if err == nil {
			wal = existing
			return nil
		}
		if !errors.Is(err, models.ErrNotFound) {
			return err
		}

		created, err := s.wallets.Save(txCtx, walletrepo.SaveWalletDTO{
			ID:        uuid.NewString(),
			DomainID:  sellingDomainID,
			OwnerType: models.WalletOwnerTypeDomain,
			OwnerID:   purchasingDomainID,
			Status:    models.WalletStatusActive,
		})
		if err != nil {
			return err
		}
		wal = created
		return nil
	})
	if errors.Is(err, models.ErrConflict) {
		if existing, findErr := s.wallets.FindByOwner(ctx, sellingDomainID, models.WalletOwnerTypeDomain, purchasingDomainID); findErr == nil {
			return existing, nil
		}
	}
	return wal, err
}

// UpsertPurchasingConfig configures automatic postpaid replenishment for the purchasing domain.
func (s *Service) UpsertPurchasingConfig(
	ctx context.Context,
	creatorID, integrationID, purchasingDomainID, sellingDomainID string,
	autoPostpaidEnabled bool,
	rawReplenishAmount string,
) (*models.LocalizationPurchasingConfig, error) {
	replenishAmt := decimal.Zero
	if strings.TrimSpace(rawReplenishAmount) != "" {
		parsed, err := decimal.NewFromString(strings.TrimSpace(rawReplenishAmount))
		if err != nil || parsed.IsNegative() {
			return nil, fmt.Errorf("%w: replenish_amount must be a non-negative decimal", models.ErrValidation)
		}
		replenishAmt = parsed
	}

	var saved *models.LocalizationPurchasingConfig
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if _, err := s.requireDomainOwner(txCtx, creatorID, purchasingDomainID); err != nil {
			return err
		}
		integ, dirTerms, _, err := s.resolveDirection(txCtx, integrationID, purchasingDomainID, sellingDomainID)
		if err != nil {
			return err
		}
		if integ.Status == models.LocalizationStatusTerminatedSettling || integ.Status == models.LocalizationStatusCompleted {
			return fmt.Errorf("%w: purchasing configuration is frozen in status %s", models.ErrConflict, integ.Status)
		}
		if autoPostpaidEnabled {
			if !dirTerms.AllowPostpaid {
				return fmt.Errorf("%w: postpaid purchasing is not permitted by selling domain", models.ErrConflict)
			}
			if !replenishAmt.GreaterThan(decimal.Zero) || replenishAmt.LessThan(dirTerms.MinPostpaidPurchase) || replenishAmt.GreaterThan(dirTerms.MaxOutstandingPostpaid) {
				return fmt.Errorf("%w: replenish_amount violates accepted postpaid contractual limits", models.ErrConflict)
			}
		}

		cfg, err := s.store.UpsertPurchasingConfig(txCtx, &models.LocalizationPurchasingConfig{
			ID:                  uuid.NewString(),
			IntegrationID:       integ.ID,
			PurchasingDomainID:  purchasingDomainID,
			SellingDomainID:     sellingDomainID,
			AutoPostpaidEnabled: autoPostpaidEnabled,
			ReplenishAmount:     replenishAmt,
		})
		if err != nil {
			return err
		}
		saved = cfg
		return nil
	})
	return saved, err
}

// GetPurchasingConfig retrieves the purchasing domain's replenishment configuration.
func (s *Service) GetPurchasingConfig(ctx context.Context, creatorID, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationPurchasingConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, purchasingDomainID); err != nil {
		return nil, err
	}
	return s.store.FindPurchasingConfig(ctx, integrationID, purchasingDomainID, sellingDomainID)
}

// GetPostpaidObligationSummary returns outstanding postpaid debt and remaining debt capacity.
func (s *Service) GetPostpaidObligationSummary(ctx context.Context, creatorID, integrationID, purchasingDomainID, sellingDomainID string) (*models.PostpaidObligationSummary, error) {
	integ, dirTerms, _, err := s.resolveDirection(ctx, integrationID, purchasingDomainID, sellingDomainID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requireDomainOwner(ctx, creatorID, purchasingDomainID); err != nil {
		if _, errSell := s.requireDomainOwner(ctx, creatorID, sellingDomainID); errSell != nil {
			return nil, err
		}
	}
	outstanding, err := s.store.GetOutstandingPostpaidAmount(ctx, integ.ID, purchasingDomainID, sellingDomainID)
	if err != nil {
		return nil, err
	}
	remaining := dirTerms.MaxOutstandingPostpaid.Sub(outstanding)
	if remaining.IsNegative() {
		remaining = decimal.Zero
	}
	return &models.PostpaidObligationSummary{
		IntegrationID:        integ.ID,
		PurchasingDomainID:   purchasingDomainID,
		SellingDomainID:      sellingDomainID,
		OutstandingAmount:    outstanding,
		MaxOutstandingAmount: dirTerms.MaxOutstandingPostpaid,
		RemainingCapacity:    remaining,
	}, nil
}

// PurchasePosition issues a postpaid Position into the purchasing domain's
// integrated wallet in sellingDomainID, strictly enforcing accepted contractual limits.
func (s *Service) PurchasePosition(ctx context.Context, creatorID string, in PurchasePositionInput) (*models.LocalizationPurchase, error) {
	if in.Arrangement == "" {
		in.Arrangement = models.PurchasingArrangementPostpaid
	}
	if in.Arrangement != models.PurchasingArrangementPostpaid {
		return nil, fmt.Errorf("%w: localization position purchases only support postpaid arrangement", models.ErrValidation)
	}
	qty, err := decimal.NewFromString(strings.TrimSpace(in.Quantity))
	if err != nil || !qty.GreaterThan(decimal.Zero) {
		return nil, fmt.Errorf("%w: quantity must be a strictly positive decimal", models.ErrValidation)
	}

	var saved *models.LocalizationPurchase
	err = s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if _, err := s.requireDomainOwner(txCtx, creatorID, in.PurchasingDomainID); err != nil {
			if _, errSell := s.requireDomainOwner(txCtx, creatorID, in.SellingDomainID); errSell != nil {
				return err
			}
		}
		integ, dirTerms, allowed, err := s.resolveDirection(txCtx, in.IntegrationID, in.PurchasingDomainID, in.SellingDomainID)
		if err != nil {
			return err
		}
		if integ.Status != models.LocalizationStatusEffective {
			return fmt.Errorf("%w: position purchases only permitted when integration is effective (status=%s)", models.ErrConflict, integ.Status)
		}
		if !allowed {
			return fmt.Errorf("%w: purchasing direction is closed", models.ErrConflict)
		}

		if in.Arrangement == models.PurchasingArrangementPrepaid && !dirTerms.AllowPrepaid {
			return fmt.Errorf("%w: prepaid purchasing is not permitted", models.ErrConflict)
		}
		if in.Arrangement == models.PurchasingArrangementPostpaid {
			if !dirTerms.AllowPostpaid {
				return fmt.Errorf("%w: postpaid purchasing is not permitted", models.ErrConflict)
			}
			if qty.LessThan(dirTerms.MinPostpaidPurchase) {
				return fmt.Errorf("%w: postpaid purchase %s is below minimum %s", models.ErrConflict, qty.String(), dirTerms.MinPostpaidPurchase.String())
			}
			outstanding, err := s.store.GetOutstandingPostpaidAmount(txCtx, integ.ID, in.PurchasingDomainID, in.SellingDomainID)
			if err != nil {
				return err
			}
			if outstanding.Add(qty).GreaterThan(dirTerms.MaxOutstandingPostpaid) {
				return fmt.Errorf("%w: postpaid purchase would exceed maximum outstanding obligation", models.ErrConflict)
			}
		}

		sellDom, err := s.domains.FindByID(txCtx, in.SellingDomainID)
		if err != nil {
			return err
		}
		if sellDom.Status != models.DomainStatusActive {
			return fmt.Errorf("%w: selling domain is not active", models.ErrConflict)
		}
		cv, err := s.customValues.FindByID(txCtx, sellDom.CustomValueID)
		if err != nil {
			return err
		}
		if cv.Status != models.CustomValueStatusActive {
			return fmt.Errorf("%w: selling domain custom value is not active", models.ErrConflict)
		}

		wal, err := s.wallets.FindByOwner(txCtx, in.SellingDomainID, models.WalletOwnerTypeDomain, in.PurchasingDomainID)
		if err != nil {
			if !errors.Is(err, models.ErrNotFound) {
				return err
			}
			wal, err = s.wallets.Save(txCtx, walletrepo.SaveWalletDTO{
				ID:        uuid.NewString(),
				DomainID:  in.SellingDomainID,
				OwnerType: models.WalletOwnerTypeDomain,
				OwnerID:   in.PurchasingDomainID,
				Status:    models.WalletStatusActive,
			})
			if err != nil {
				return err
			}
		}
		if wal.Status != models.WalletStatusActive {
			return fmt.Errorf("%w: integrated wallet is not active", models.ErrConflict)
		}

		pos, err := s.positions.Save(txCtx, posrepo.SavePositionDTO{
			ID:            uuid.NewString(),
			DomainID:      in.SellingDomainID,
			WalletID:      wal.ID,
			CustomValueID: cv.ID,
			Quantity:      qty,
			Reference:     in.Reference,
		})
		if err != nil {
			return err
		}

		lp, err := s.store.SavePurchase(txCtx, &models.LocalizationPurchase{
			ID:                 uuid.NewString(),
			IntegrationID:      integ.ID,
			PurchasingDomainID: in.PurchasingDomainID,
			SellingDomainID:    in.SellingDomainID,
			IntegratedWalletID: wal.ID,
			PositionID:         pos.ID,
			Arrangement:        in.Arrangement,
			Quantity:           qty,
		})
		if err != nil {
			return err
		}
		saved = lp
		return nil
	})
	return saved, err
}

// IsHolderEligible checks whether an individual wallet holder is eligible under the integration's onboard.
func (s *Service) IsHolderEligible(ctx context.Context, integrationID, holderID string) (bool, error) {
	integ, err := s.store.FindByID(ctx, integrationID)
	if err != nil {
		return false, err
	}
	return s.store.IsHolderMemberOfOnboard(ctx, integ.OnboardID, holderID)
}

func (s *Service) requireDomainOwner(ctx context.Context, creatorID, domainID string) (*models.Domain, error) {
	dom, err := s.domains.FindByID(ctx, domainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: domain %s does not belong to creator", models.ErrForbidden, domainID)
	}
	return dom, nil
}

func (s *Service) requireParticipant(ctx context.Context, creatorID, integrationID, domainID string) (*models.LocalizationIntegration, string, error) {
	integ, err := s.store.LockIntegrationForUpdate(ctx, integrationID)
	if err != nil {
		return nil, "", err
	}
	var side string
	switch domainID {
	case integ.DomainAID:
		side = "A"
	case integ.DomainBID:
		side = "B"
	default:
		return nil, "", fmt.Errorf("%w: domain %s is not a participant in integration %s", models.ErrForbidden, domainID, integrationID)
	}
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, "", err
	}
	return integ, side, nil
}

func (s *Service) resolveDirection(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationIntegration, models.DirectionTerms, bool, error) {
	integ, err := s.store.LockIntegrationForUpdate(ctx, integrationID)
	if err != nil {
		return nil, models.DirectionTerms{}, false, err
	}
	if purchasingDomainID == integ.DomainBID && sellingDomainID == integ.DomainAID {
		return integ, integ.Terms.AToB, integ.AllowAToB, nil
	}
	if purchasingDomainID == integ.DomainAID && sellingDomainID == integ.DomainBID {
		return integ, integ.Terms.BToA, integ.AllowBToA, nil
	}
	return nil, models.DirectionTerms{}, false, fmt.Errorf("%w: domain pair does not match integration", models.ErrValidation)
}

func validateTerms(t models.IntegrationTerms) error {
	for _, d := range []models.DirectionTerms{t.AToB, t.BToA} {
		if d.MinPostpaidPurchase.IsNegative() || d.MaxOutstandingPostpaid.IsNegative() {
			return fmt.Errorf("%w: postpaid limits must be non-negative", models.ErrValidation)
		}
	}
	return nil
}
