package barter_exchange

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/localization"
	"wallet-base/internal/storage/repositories"
	barterrepo "wallet-base/internal/storage/repositories/barter_exchange"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	locrepo "wallet-base/internal/storage/repositories/localization"
	userepo "wallet-base/internal/storage/repositories/usage"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// InitiateInput defines parameters for initiating a BarterExchange.
type InitiateInput struct {
	IntegrationID         string `json:"integration_id"`
	RequestingDomainID    string `json:"requesting_domain_id"`
	ParticipatingHolderID string `json:"participating_holder_id"`
	RequestedAmount       string `json:"requested_amount"`
	TTLSeconds            *int64 `json:"ttl_seconds,omitempty"`
}

// CallInEligibility describes whether a BarterExchange can currently be called in.
type CallInEligibility struct {
	BarterExchangeID string                       `json:"barter_exchange_id"`
	Eligible         bool                         `json:"eligible"`
	Status           models.BarterExchangeStatus  `json:"status"`
	Reason           string                       `json:"reason,omitempty"`
	ExpiresAt        *time.Time                   `json:"expires_at,omitempty"`
}

// PreparationStatus reports preparation progress and Position Purchasing Obligation outcomes.
type PreparationStatus struct {
	BarterExchangeID           string                       `json:"barter_exchange_id"`
	Status                     models.BarterExchangeStatus  `json:"status"`
	PreparationStartedAt       time.Time                    `json:"preparation_started_at"`
	PreparationCompletedAt     *time.Time                   `json:"preparation_completed_at,omitempty"`
	PreparationFailureReason   string                       `json:"preparation_failure_reason,omitempty"`
	PositionPurchasingOutcomes []models.BarterObligation    `json:"position_purchasing_outcomes"`
}

type barterObligationDef struct {
	IntegratedWalletID    string          `json:"integrated_wallet_id"`
	RequestingDomainID    string          `json:"requesting_domain_id"`
	RequestedCustomValue  string          `json:"requested_custom_value_id"`
	RequestedAmount       decimal.Decimal `json:"requested_amount"`
	ParticipatingWalletID string          `json:"participating_wallet_id"`
	PurchasingDomainID    string          `json:"purchasing_domain_id"`
	ConvertedCustomValue  string          `json:"converted_custom_value_id"`
	ConvertedAmount       decimal.Decimal `json:"converted_amount"`
}

type posPurchaseObligationDef struct {
	IntegrationID      string               `json:"integration_id"`
	PurchasingDomainID string               `json:"purchasing_domain_id"`
	SellingDomainID    string               `json:"selling_domain_id"`
	Quantity           decimal.Decimal      `json:"quantity"`
	ReferenceType      models.ReferenceType `json:"reference_type,omitempty"`
	ReferenceID        string               `json:"reference_id,omitempty"`
}

// Service orchestrates BarterExchange initiation, balance locking, preparation, call-in, cancellation, and expiration.
type Service struct {
	store        barterrepo.BarterExchangeStore
	locStore     locrepo.LocalizationStore
	domains      domrepo.DomainStore
	customValues cvrepo.CustomValueStore
	wallets      walletrepo.WalletStore
	usages       userepo.UsageStore
	convSvc      *conversion.Service
	locSvc       *localization.Service
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new barter_exchange Service.
func NewService(
	store barterrepo.BarterExchangeStore,
	locStore locrepo.LocalizationStore,
	domains domrepo.DomainStore,
	customValues cvrepo.CustomValueStore,
	wallets walletrepo.WalletStore,
	usages userepo.UsageStore,
	convSvc *conversion.Service,
	locSvc *localization.Service,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:        store,
		locStore:     locStore,
		domains:      domains,
		customValues: customValues,
		wallets:      wallets,
		usages:       usages,
		convSvc:      convSvc,
		locSvc:       locSvc,
		txMgr:        txMgr,
		audit:        auditSvc,
	}
}

// Initiate validates, captures Conversion, locks B-Credit balance, creates Reservations & Obligations,
// runs preparation, and triggers automatic call-in if configured.
func (s *Service) Initiate(ctx context.Context, creatorID string, in InitiateInput) (*models.BarterExchange, error) {
	integID := strings.TrimSpace(in.IntegrationID)
	holderID := strings.TrimSpace(in.ParticipatingHolderID)
	reqDomInput := strings.TrimSpace(in.RequestingDomainID)
	if integID == "" || holderID == "" {
		return nil, fmt.Errorf("%w: integration_id and participating_holder_id are required", models.ErrValidation)
	}
	reqAmt, err := decimal.NewFromString(strings.TrimSpace(in.RequestedAmount))
	if err != nil || !reqAmt.GreaterThan(decimal.Zero) {
		return nil, fmt.Errorf("%w: requested_amount must be a strictly positive decimal", models.ErrValidation)
	}

	integ, err := s.locStore.FindByID(ctx, integID)
	if err != nil {
		return nil, err
	}
	if integ.Status != models.LocalizationStatusEffective && integ.Status != models.LocalizationStatusTerminatedSettling {
		return nil, fmt.Errorf("%w: localization integration must be effective or terminated_settling (status=%s)", models.ErrConflict, integ.Status)
	}

	reqDomID, purDomID, dirAllowed, err := s.resolveExchangeDomains(ctx, creatorID, integ, reqDomInput)
	if err != nil {
		return nil, err
	}
	if !dirAllowed {
		return nil, fmt.Errorf("%w: integration direction does not authorize purchasing domain to purchase requesting domain positions", models.ErrConflict)
	}

	eligible, err := s.locStore.IsHolderMemberOfOnboard(ctx, integ.OnboardID, holderID)
	if err != nil {
		return nil, err
	}
	if !eligible {
		return nil, fmt.Errorf("%w: participating holder is not eligible in the integration onboard", models.ErrForbidden)
	}

	reqDom, err := s.domains.FindByID(ctx, reqDomID)
	if err != nil {
		return nil, err
	}
	purDom, err := s.domains.FindByID(ctx, purDomID)
	if err != nil {
		return nil, err
	}
	if reqDom.Status != models.DomainStatusActive || purDom.Status != models.DomainStatusActive {
		return nil, fmt.Errorf("%w: both participating domains must be active", models.ErrConflict)
	}

	partWallet, err := s.wallets.FindByOwner(ctx, purDom.ID, models.WalletOwnerTypeIndividual, holderID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, fmt.Errorf("%w: participating holder has no wallet in purchasing domain", models.ErrValidation)
		}
		return nil, err
	}
	if partWallet.Status != models.WalletStatusActive {
		return nil, fmt.Errorf("%w: participating wallet must be active", models.ErrConflict)
	}

	intWallet, err := s.locSvc.EstablishOrGetIntegratedWallet(ctx, creatorID, integ.ID, purDom.ID, reqDom.ID)
	if err != nil {
		return nil, err
	}
	if intWallet.Status != models.WalletStatusActive {
		return nil, fmt.Errorf("%w: integrated wallet must be active", models.ErrConflict)
	}
	if integ.Status == models.LocalizationStatusTerminatedSettling {
		intAvail, bErr := s.wallets.GetWalletBalance(ctx, intWallet.ID)
		if bErr != nil {
			return nil, bErr
		}
		if intAvail.LessThan(reqAmt) {
			return nil, fmt.Errorf("%w: integrated wallet balance %s cannot afford %s during terminated_settling", models.ErrConflict, intAvail.String(), reqAmt.String())
		}
	}

	defaults, err := s.store.GetPlatformDefaults(ctx)
	if err != nil {
		return nil, err
	}
	effectiveTTL := defaults.DefaultTTLSeconds
	if in.TTLSeconds != nil {
		if *in.TTLSeconds < defaults.MinTTLSeconds || *in.TTLSeconds > defaults.MaxTTLSeconds {
			return nil, fmt.Errorf("%w: ttl_seconds must be between %d and %d", models.ErrValidation, defaults.MinTTLSeconds, defaults.MaxTTLSeconds)
		}
		effectiveTTL = *in.TTLSeconds
	}

	// Capture Conversion using A's (requesting domain's) provider preferences outside any DB tx.
	conv, err := s.convSvc.Convert(ctx, creatorID, conversion.ConvertInput{
		SourceType:      models.ConversionValueKindCustomValue,
		SourceID:        reqDom.CustomValueID,
		SourceAmount:    reqAmt.String(),
		DestinationType: models.ConversionValueKindCustomValue,
		DestinationID:   purDom.CustomValueID,
		DomainContextID: reqDom.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("capture conversion: %w", err)
	}
	if conv.DestinationAmount == nil || !conv.DestinationAmount.GreaterThan(decimal.Zero) {
		return nil, fmt.Errorf("%w: conversion produced invalid destination amount", models.ErrConflict)
	}
	convertedAmt := *conv.DestinationAmount

	// Snapshot B's configurations before entering atomic initiation transaction.
	wbCfg, err := s.findOptionalWBConfig(ctx, integ.ID, purDom.ID)
	if err != nil {
		return nil, err
	}
	ppCfg, err := s.findOptionalPPConfig(ctx, integ.ID, purDom.ID, reqDom.ID)
	if err != nil {
		return nil, err
	}
	locPurchCfg, err := s.findOptionalLocPurchConfig(ctx, integ.ID, purDom.ID, reqDom.ID)
	if err != nil {
		return nil, err
	}
	autoCfg, err := s.findOptionalAutoCallInConfig(ctx, integ.ID, purDom.ID)
	if err != nil {
		return nil, err
	}

	autoEnabled := false
	retryIntervals := defaults.DefaultRetryIntervalsSec
	maxRetries := defaults.DefaultMaxRetries
	if autoCfg != nil {
		autoEnabled = autoCfg.Enabled
		if len(autoCfg.RetryIntervalsSeconds) > 0 {
			retryIntervals = autoCfg.RetryIntervalsSeconds
		}
		maxRetries = autoCfg.MaxRetries
	}

	var exchange *models.BarterExchange
	var prepObligations []models.BarterObligation

	err = s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		lockedWal, err := s.wallets.LockForUpdate(txCtx, partWallet.ID)
		if err != nil {
			return err
		}
		if lockedWal.Status != models.WalletStatusActive {
			return fmt.Errorf("%w: participating wallet is not active", models.ErrConflict)
		}
		avail, err := s.wallets.GetWalletBalance(txCtx, lockedWal.ID)
		if err != nil {
			return err
		}
		if avail.LessThan(convertedAmt) {
			return fmt.Errorf("%w: insufficient participating wallet balance (available %s, required %s)", models.ErrConflict, avail.String(), convertedAmt.String())
		}

		now := time.Now().UTC()
		exID := uuid.NewString()
		savedEx, err := s.store.Save(txCtx, &models.BarterExchange{
			ID:                        exID,
			RequestingDomainID:        reqDom.ID,
			PurchasingDomainID:        purDom.ID,
			IntegrationID:             integ.ID,
			ParticipatingHolderID:     holderID,
			ParticipatingWalletID:     lockedWal.ID,
			IntegratedWalletID:        intWallet.ID,
			RequestedCustomValueID:    reqDom.CustomValueID,
			RequestedAmount:           reqAmt,
			ConvertedCustomValueID:    purDom.CustomValueID,
			ConvertedAmount:           convertedAmt,
			ConversionID:              conv.ID,
			Status:                    models.BarterStatusPreparing,
			PreparationTimeoutSeconds: defaults.PreparationTimeoutSeconds,
			PreparationStartedAt:      now,
			EffectiveTTLSeconds:       effectiveTTL,
			AutoCallInEnabled:         autoEnabled,
			RetryIntervalsSeconds:     retryIntervals,
			MaxRetries:                maxRetries,
		})
		if err != nil {
			return err
		}
		exchange = savedEx

		// 1. Essential Reservation (owned by A) + Essential Barter Obligation
		essRes, err := s.store.SaveReservation(txCtx, &models.BarterReservation{
			ID: uuid.NewString(), BarterExchangeID: exID, OwnerDomainID: reqDom.ID, Kind: models.ReservationKindEssential,
		})
		if err != nil {
			return err
		}
		barterDef, _ := json.Marshal(barterObligationDef{
			IntegratedWalletID:    intWallet.ID,
			RequestingDomainID:    reqDom.ID,
			RequestedCustomValue:  reqDom.CustomValueID,
			RequestedAmount:       reqAmt,
			ParticipatingWalletID: lockedWal.ID,
			PurchasingDomainID:    purDom.ID,
			ConvertedCustomValue:  purDom.CustomValueID,
			ConvertedAmount:       convertedAmt,
		})
		if _, err := s.store.SaveObligation(txCtx, &models.BarterObligation{
			ID: uuid.NewString(), BarterExchangeID: exID, ReservationID: &essRes.ID,
			ObligationType: models.ObligationTypeBarter, OwnerDomainID: reqDom.ID,
			Definition: barterDef, OutcomeStatus: models.ObligationOutcomePending,
		}); err != nil {
			return err
		}

		// 2. Immediately lock the required B-Credit amount BEFORE preparation operations
		if _, err := s.store.SaveLock(txCtx, &models.WalletBalanceLock{
			ID: uuid.NewString(), BarterExchangeID: exID, WalletID: lockedWal.ID,
			Amount: convertedAmt, Status: models.BalanceLockActive,
		}); err != nil {
			return err
		}

		// 3. Optional Reservation (owned by B) ONLY when Wallet Balancing Configuration produces obligations
		if wbCfg != nil && wbCfg.Enabled {
			var wbRules []models.WalletBalancingRule
			if wbCfg.DefaultBalancing {
				wbRules = append(wbRules, models.WalletBalancingRule{
					Amount:        convertedAmt.String(),
					ReferenceType: models.ReferenceTypeBarter,
					ReferenceID:   exID,
				})
			}
			wbRules = append(wbRules, wbCfg.Rules...)

			if len(wbRules) > 0 {
				optRes, err := s.store.SaveReservation(txCtx, &models.BarterReservation{
					ID: uuid.NewString(), BarterExchangeID: exID, OwnerDomainID: purDom.ID, Kind: models.ReservationKindOptional,
				})
				if err != nil {
					return err
				}
				for _, rule := range wbRules {
					ruleJSON, _ := json.Marshal(rule)
					if _, err := s.store.SaveObligation(txCtx, &models.BarterObligation{
						ID: uuid.NewString(), BarterExchangeID: exID, ReservationID: &optRes.ID,
						ObligationType: models.ObligationTypeWalletBalancing, OwnerDomainID: purDom.ID,
						OriginConfigID: wbCfg.ID, Definition: ruleJSON, OutcomeStatus: models.ObligationOutcomePending,
					}); err != nil {
						return err
					}
				}
			}
		}

		// 4. Position Purchasing Obligations (NOT in optional Reservation; executed during preparation)
		// Skipped during terminated_settling because new Position purchases are prohibited.
		if integ.Status == models.LocalizationStatusEffective {
			if ppCfg != nil && ppCfg.Enabled {
				for _, rule := range ppCfg.Rules {
					qty, qErr := decimal.NewFromString(strings.TrimSpace(rule.Quantity))
					if qErr != nil || !qty.GreaterThan(decimal.Zero) {
						continue
					}
					defJSON, _ := json.Marshal(posPurchaseObligationDef{
						IntegrationID: integ.ID, PurchasingDomainID: purDom.ID, SellingDomainID: reqDom.ID,
						Quantity: qty, ReferenceType: rule.ReferenceType, ReferenceID: rule.ReferenceID,
					})
					ob, err := s.store.SaveObligation(txCtx, &models.BarterObligation{
						ID: uuid.NewString(), BarterExchangeID: exID, ReservationID: nil,
						ObligationType: models.ObligationTypePositionPurchasing, OwnerDomainID: purDom.ID,
						OriginConfigID: ppCfg.ID, Definition: defJSON, OutcomeStatus: models.ObligationOutcomePending,
					})
					if err != nil {
						return err
					}
					prepObligations = append(prepObligations, *ob)
				}
			} else if locPurchCfg != nil && locPurchCfg.AutoPostpaidEnabled && locPurchCfg.ReplenishAmount.GreaterThan(decimal.Zero) {
				defJSON, _ := json.Marshal(posPurchaseObligationDef{
					IntegrationID: integ.ID, PurchasingDomainID: purDom.ID, SellingDomainID: reqDom.ID,
					Quantity: locPurchCfg.ReplenishAmount, ReferenceType: "localized-integration", ReferenceID: exID,
				})
				ob, err := s.store.SaveObligation(txCtx, &models.BarterObligation{
					ID: uuid.NewString(), BarterExchangeID: exID, ReservationID: nil,
					ObligationType: models.ObligationTypePositionPurchasing, OwnerDomainID: purDom.ID,
					OriginConfigID: locPurchCfg.ID, Definition: defJSON, OutcomeStatus: models.ObligationOutcomePending,
				})
				if err != nil {
					return err
				}
				prepObligations = append(prepObligations, *ob)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Execute preparation outside long-lived DB transaction.
	prepared, err := s.runPreparation(ctx, exchange, prepObligations, purDom.CreatorID)
	if err != nil {
		return nil, err
	}

	if prepared.Status == models.BarterStatusReadyForCallIn && prepared.AutoCallInEnabled {
		_, _ = s.executeCallIn(ctx, prepared.ID, models.CallInSourceAutomatic, prepared.PurchasingDomainID)
		if latest, lErr := s.store.FindByID(ctx, prepared.ID); lErr == nil {
			return latest, nil
		}
	}
	return prepared, nil
}

func (s *Service) runPreparation(ctx context.Context, ex *models.BarterExchange, prepObs []models.BarterObligation, purchasingCreatorID string) (*models.BarterExchange, error) {
	prepDeadline := ex.PreparationStartedAt.Add(time.Duration(ex.PreparationTimeoutSeconds) * time.Second)

	for _, ob := range prepObs {
		if time.Now().UTC().After(prepDeadline) {
			return s.failPreparation(ctx, ex.ID, "preparation timeout exceeded")
		}

		var def posPurchaseObligationDef
		if err := json.Unmarshal(ob.Definition, &def); err != nil {
			_, _ = s.store.UpdateObligationOutcome(ctx, ob.ID, models.ObligationOutcomeFailed, "invalid obligation definition", nil)
			continue
		}

		var ref *models.TypedReference
		if def.ReferenceType != "" && def.ReferenceID != "" {
			ref = &models.TypedReference{Type: def.ReferenceType, ReferenceID: def.ReferenceID}
		}

		lp, pErr := s.locSvc.PurchasePosition(ctx, purchasingCreatorID, localization.PurchasePositionInput{
			IntegrationID:      def.IntegrationID,
			PurchasingDomainID: def.PurchasingDomainID,
			SellingDomainID:    def.SellingDomainID,
			Arrangement:        models.PurchasingArrangementPostpaid,
			Quantity:           def.Quantity.String(),
			Reference:          ref,
		})
		if pErr != nil {
			_, _ = s.store.UpdateObligationOutcome(ctx, ob.ID, models.ObligationOutcomeFailed, pErr.Error(), nil)
		} else {
			posID := lp.PositionID
			_, _ = s.store.UpdateObligationOutcome(ctx, ob.ID, models.ObligationOutcomeSucceeded, "", &posID)
		}
	}

	if time.Now().UTC().After(prepDeadline) {
		return s.failPreparation(ctx, ex.ID, "preparation timeout exceeded")
	}

	var readyEx *models.BarterExchange
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		locked, err := s.store.LockForUpdate(txCtx, ex.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.BarterStatusPreparing {
			readyEx = locked
			return nil
		}
		now := time.Now().UTC()
		exp := now.Add(time.Duration(locked.EffectiveTTLSeconds) * time.Second)
		locked.Status = models.BarterStatusReadyForCallIn
		locked.PreparationCompletedAt = &now
		locked.ReadyAt = &now
		locked.ExpiresAt = &exp
		updated, err := s.store.UpdateExchange(txCtx, locked)
		if err != nil {
			return err
		}
		readyEx = updated
		return nil
	})
	return readyEx, err
}

func (s *Service) failPreparation(ctx context.Context, exchangeID, reason string) (*models.BarterExchange, error) {
	var failedEx *models.BarterExchange
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		locked, err := s.store.LockForUpdate(txCtx, exchangeID)
		if err != nil {
			return err
		}
		if locked.Status != models.BarterStatusPreparing {
			failedEx = locked
			return nil
		}
		now := time.Now().UTC()
		locked.Status = models.BarterStatusPreparationFailed
		locked.PreparationCompletedAt = &now
		locked.PreparationFailureReason = reason
		updated, err := s.store.UpdateExchange(txCtx, locked)
		if err != nil {
			return err
		}
		lock, lErr := s.store.FindLockByExchangeID(txCtx, locked.ID)
		if lErr == nil && lock.Status == models.BalanceLockActive {
			if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
				return err
			}
		}
		failedEx = updated
		return nil
	})
	return failedEx, err
}

// CallIn manually executes a ready BarterExchange as the authorised purchasing domain (B).
func (s *Service) CallIn(ctx context.Context, creatorID, exchangeID string) (*models.BarterExchange, error) {
	if strings.TrimSpace(exchangeID) == "" {
		return nil, fmt.Errorf("%w: barter_exchange_id is required", models.ErrValidation)
	}
	ex, err := s.store.FindByID(ctx, exchangeID)
	if err != nil {
		return nil, err
	}
	purDom, err := s.domains.FindByID(ctx, ex.PurchasingDomainID)
	if err != nil {
		return nil, err
	}
	if purDom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: only the purchasing domain may call in this barter exchange", models.ErrForbidden)
	}
	return s.executeCallIn(ctx, ex.ID, models.CallInSourceManual, purDom.ID)
}

// ProcessDueAutoCallIns executes all BarterExchanges whose automatic retry time has arrived.
func (s *Service) ProcessDueAutoCallIns(ctx context.Context, limit int) (int, error) {
	due, err := s.store.ListDueAutoCallIns(ctx, time.Now().UTC(), limit)
	if err != nil {
		return 0, err
	}
	succeeded := 0
	for _, ex := range due {
		if ctx.Err() != nil {
			return succeeded, ctx.Err()
		}
		if _, err := s.executeCallIn(ctx, ex.ID, models.CallInSourceAutomatic, ex.PurchasingDomainID); err == nil {
			succeeded++
		}
	}
	return succeeded, nil
}

// RunAutoCallInWorker runs the periodic due auto-call-in processor until ctx is cancelled.
func (s *Service) RunAutoCallInWorker(ctx context.Context, pollInterval time.Duration, batchSize int) error {
	if ctx == nil {
		return fmt.Errorf("context is required")
	}
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 50
	}

	if _, err := s.ProcessDueAutoCallIns(ctx, batchSize); err != nil && ctx.Err() == nil {
		log.Printf("[AUTO-CALLIN] initial batch failed: %v", err)
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if processed, err := s.ProcessDueAutoCallIns(ctx, batchSize); err != nil && ctx.Err() == nil {
				log.Printf("[AUTO-CALLIN] batch failed: %v", err)
			} else if processed > 0 {
				log.Printf("[AUTO-CALLIN] executed %d due auto call-in(s)", processed)
			}
		}
	}
}

func (s *Service) executeCallIn(ctx context.Context, exchangeID string, source models.CallInSource, actorDomainID string) (*models.BarterExchange, error) {
	var result *models.BarterExchange
	var execErr error

	txErr := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ex, err := s.store.LockForUpdate(txCtx, exchangeID)
		if err != nil {
			return err
		}
		if ex.Status == models.BarterStatusExecuted {
			result = ex
			return nil
		}
		if ex.Status != models.BarterStatusReadyForCallIn {
			return fmt.Errorf("%w: barter exchange is not ready for call-in (status=%s)", models.ErrConflict, ex.Status)
		}

		now := time.Now().UTC()
		if ex.ExpiresAt != nil && !now.Before(*ex.ExpiresAt) {
			ex.Status = models.BarterStatusExpired
			ex.ExpiredAt = &now
			ex.NextRetryAt = nil
			if _, err := s.store.UpdateExchange(txCtx, ex); err != nil {
				return err
			}
			if lock, lErr := s.store.FindLockByExchangeID(txCtx, ex.ID); lErr == nil && lock.Status == models.BalanceLockActive {
				if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
					return err
				}
			}
			result = ex
			execErr = fmt.Errorf("%w: barter exchange has expired", models.ErrConflict)
			return nil
		}

		// Execution is admitted! Gather all Reservation Obligations and execute atomically.
		obs, err := s.store.ListObligationsByExchange(txCtx, ex.ID)
		if err != nil {
			return err
		}

		for _, ob := range obs {
			if ob.ReservationID == nil {
				continue // Position Purchasing Obligations are never executed during call-in
			}
			switch ob.ObligationType {
			case models.ObligationTypeBarter:
				if err := s.executeBarterObligation(txCtx, ex, ob); err != nil {
					return err
				}
			case models.ObligationTypeWalletBalancing:
				if err := s.executeWalletBalancingObligation(txCtx, ex, ob); err != nil {
					return err
				}
			}
			if _, err := s.store.UpdateObligationOutcome(txCtx, ob.ID, models.ObligationOutcomeSucceeded, "", nil); err != nil {
				return err
			}
		}

		ex.Status = models.BarterStatusExecuted
		ex.ExecutedAt = &now
		ex.NextRetryAt = nil
		updated, err := s.store.UpdateExchange(txCtx, ex)
		if err != nil {
			return err
		}
		if _, err := s.store.SaveCallInAttempt(txCtx, &models.BarterCallInAttempt{
			ID: uuid.NewString(), BarterExchangeID: ex.ID, Source: source,
			InitiatedByDomainID: actorDomainID, Outcome: models.TrialOutcomeSucceeded,
		}); err != nil {
			return err
		}
		result = updated
		return nil
	})

	if txErr != nil {
		// Record failed attempt in an independent transaction (never rolling back the failed attempt record).
		_ = s.recordFailedCallInAttempt(ctx, exchangeID, source, actorDomainID, txErr.Error())
		return nil, txErr
	}
	if execErr != nil {
		return nil, execErr
	}
	return result, nil
}

func (s *Service) executeBarterObligation(txCtx context.Context, ex *models.BarterExchange, ob models.BarterObligation) error {
	var def barterObligationDef
	if err := json.Unmarshal(ob.Definition, &def); err != nil {
		return fmt.Errorf("invalid barter obligation definition: %w", err)
	}

	// 1. Use RequestedAmount of A-Credit from B's integrated wallet in A
	intWal, err := s.wallets.LockForUpdate(txCtx, def.IntegratedWalletID)
	if err != nil {
		return err
	}
	if intWal.Status != models.WalletStatusActive {
		return fmt.Errorf("%w: integrated wallet is not active", models.ErrConflict)
	}
	intAvail, err := s.wallets.GetWalletBalance(txCtx, intWal.ID)
	if err != nil {
		return err
	}
	if intAvail.LessThan(def.RequestedAmount) {
		return fmt.Errorf("%w: insufficient integrated wallet balance (available %s, required %s)", models.ErrConflict, intAvail.String(), def.RequestedAmount.String())
	}
	if _, err := s.usages.Save(txCtx, userepo.SaveUsageDTO{
		ID: uuid.NewString(), DomainID: def.RequestingDomainID, WalletID: intWal.ID,
		CustomValueID: def.RequestedCustomValue, Quantity: def.RequestedAmount,
		Reference: models.TypedReference{Type: "barter", ReferenceID: ex.ID},
	}); err != nil {
		return err
	}

	// 2. Lock participating wallet in B, consume its balance lock, and record Usage of ConvertedAmount
	partWal, err := s.wallets.LockForUpdate(txCtx, def.ParticipatingWalletID)
	if err != nil {
		return err
	}
	if partWal.Status != models.WalletStatusActive {
		return fmt.Errorf("%w: participating wallet is not active", models.ErrConflict)
	}
	lock, err := s.store.FindLockByExchangeID(txCtx, ex.ID)
	if err != nil {
		return err
	}
	if lock.Status != models.BalanceLockActive {
		return fmt.Errorf("%w: balance lock is not active", models.ErrConflict)
	}
	if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockConsumed); err != nil {
		return err
	}

	partAvail, err := s.wallets.GetWalletBalance(txCtx, partWal.ID)
	if err != nil {
		return err
	}
	if partAvail.LessThan(def.ConvertedAmount) {
		return fmt.Errorf("%w: insufficient participating wallet balance (available %s, required %s)", models.ErrConflict, partAvail.String(), def.ConvertedAmount.String())
	}
	if _, err := s.usages.Save(txCtx, userepo.SaveUsageDTO{
		ID: uuid.NewString(), DomainID: def.PurchasingDomainID, WalletID: partWal.ID,
		CustomValueID: def.ConvertedCustomValue, Quantity: def.ConvertedAmount,
		Reference: models.TypedReference{Type: "barter", ReferenceID: ex.ID},
	}); err != nil {
		return err
	}
	return nil
}

func (s *Service) executeWalletBalancingObligation(txCtx context.Context, ex *models.BarterExchange, ob models.BarterObligation) error {
	var rule models.WalletBalancingRule
	if err := json.Unmarshal(ob.Definition, &rule); err != nil {
		return fmt.Errorf("invalid wallet balancing rule: %w", err)
	}
	amt, err := decimal.NewFromString(strings.TrimSpace(rule.Amount))
	if err != nil || !amt.GreaterThan(decimal.Zero) {
		return fmt.Errorf("%w: invalid wallet balancing amount", models.ErrValidation)
	}
	wal, err := s.wallets.LockForUpdate(txCtx, ex.ParticipatingWalletID)
	if err != nil {
		return err
	}
	if wal.DomainID != ex.PurchasingDomainID || wal.Status != models.WalletStatusActive {
		return fmt.Errorf("%w: participating wallet invalid or inactive", models.ErrConflict)
	}
	avail, err := s.wallets.GetWalletBalance(txCtx, wal.ID)
	if err != nil {
		return err
	}
	if avail.LessThan(amt) {
		return fmt.Errorf("%w: insufficient balance for wallet balancing obligation", models.ErrConflict)
	}
	refType := rule.ReferenceType
	if refType == "" {
		refType = models.ReferenceTypeBarter
	}
	refID := rule.ReferenceID
	if refID == "" {
		refID = ex.ID
	}
	if _, err := s.usages.Save(txCtx, userepo.SaveUsageDTO{
		ID: uuid.NewString(), DomainID: ex.PurchasingDomainID, WalletID: wal.ID,
		CustomValueID: ex.ConvertedCustomValueID, Quantity: amt,
		Reference: models.TypedReference{Type: refType, ReferenceID: refID, URL: rule.ReferenceURL},
	}); err != nil {
		return err
	}
	return nil
}

func (s *Service) recordFailedCallInAttempt(ctx context.Context, exchangeID string, source models.CallInSource, actorDomainID, reason string) error {
	return s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ex, err := s.store.LockForUpdate(txCtx, exchangeID)
		if err != nil {
			return err
		}
		if _, err := s.store.SaveCallInAttempt(txCtx, &models.BarterCallInAttempt{
			ID: uuid.NewString(), BarterExchangeID: ex.ID, Source: source,
			InitiatedByDomainID: actorDomainID, Outcome: models.TrialOutcomeFailed, FailureReason: reason,
		}); err != nil {
			return err
		}
		if ex.Status != models.BarterStatusReadyForCallIn {
			return nil
		}

		now := time.Now().UTC()
		if ex.ExpiresAt != nil && !now.Before(*ex.ExpiresAt) {
			ex.Status = models.BarterStatusExpired
			ex.ExpiredAt = &now
			ex.NextRetryAt = nil
			if lock, lErr := s.store.FindLockByExchangeID(txCtx, ex.ID); lErr == nil && lock.Status == models.BalanceLockActive {
				if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
					return err
				}
			}
		} else if ex.AutoCallInEnabled && ex.RetryAttemptCount < ex.MaxRetries && len(ex.RetryIntervalsSeconds) > 0 {
			idx := ex.RetryAttemptCount
			if idx >= len(ex.RetryIntervalsSeconds) {
				idx = len(ex.RetryIntervalsSeconds) - 1
			}
			ex.RetryAttemptCount++
			next := now.Add(time.Duration(ex.RetryIntervalsSeconds[idx]) * time.Second)
			if ex.ExpiresAt == nil || next.Before(*ex.ExpiresAt) {
				ex.NextRetryAt = &next
			} else {
				ex.NextRetryAt = nil
			}
		} else {
			ex.NextRetryAt = nil
		}
		_, err = s.store.UpdateExchange(txCtx, ex)
		return err
	})
}

// Cancel cancels an unexecuted, unexpired BarterExchange as the authorised requesting domain (A).
func (s *Service) Cancel(ctx context.Context, creatorID, exchangeID string) (*models.BarterExchange, error) {
	if strings.TrimSpace(exchangeID) == "" {
		return nil, fmt.Errorf("%w: barter_exchange_id is required", models.ErrValidation)
	}

	var cancelled *models.BarterExchange
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ex, err := s.store.LockForUpdate(txCtx, exchangeID)
		if err != nil {
			return err
		}
		reqDom, err := s.domains.FindByID(txCtx, ex.RequestingDomainID)
		if err != nil {
			return err
		}
		if reqDom.CreatorID != creatorID {
			return fmt.Errorf("%w: only the requesting domain may cancel this barter exchange", models.ErrForbidden)
		}
		if ex.Status == models.BarterStatusExecuted || ex.Status == models.BarterStatusCancelled ||
			ex.Status == models.BarterStatusExpired || ex.Status == models.BarterStatusPreparationFailed {
			return fmt.Errorf("%w: barter exchange cannot be cancelled in status %s", models.ErrConflict, ex.Status)
		}

		now := time.Now().UTC()
		if ex.ExpiresAt != nil && !now.Before(*ex.ExpiresAt) {
			ex.Status = models.BarterStatusExpired
			ex.ExpiredAt = &now
			ex.NextRetryAt = nil
			if _, err := s.store.UpdateExchange(txCtx, ex); err != nil {
				return err
			}
			if lock, lErr := s.store.FindLockByExchangeID(txCtx, ex.ID); lErr == nil && lock.Status == models.BalanceLockActive {
				if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
					return err
				}
			}
			return fmt.Errorf("%w: barter exchange has already expired", models.ErrConflict)
		}

		ex.Status = models.BarterStatusCancelled
		ex.CancelledAt = &now
		ex.NextRetryAt = nil
		updated, err := s.store.UpdateExchange(txCtx, ex)
		if err != nil {
			return err
		}
		if lock, lErr := s.store.FindLockByExchangeID(txCtx, ex.ID); lErr == nil && lock.Status == models.BalanceLockActive {
			if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
				return err
			}
		}
		cancelled = updated
		return nil
	})
	return cancelled, err
}

// ExpireIfPastDeadline enforces expiration on a ready BarterExchange whose TTL deadline has passed.
func (s *Service) ExpireIfPastDeadline(ctx context.Context, exchangeID string) (*models.BarterExchange, error) {
	var expired *models.BarterExchange
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		ex, err := s.store.LockForUpdate(txCtx, exchangeID)
		if err != nil {
			return err
		}
		if ex.Status != models.BarterStatusReadyForCallIn {
			expired = ex
			return nil
		}
		now := time.Now().UTC()
		if ex.ExpiresAt == nil || now.Before(*ex.ExpiresAt) {
			expired = ex
			return nil
		}
		ex.Status = models.BarterStatusExpired
		ex.ExpiredAt = &now
		ex.NextRetryAt = nil
		updated, err := s.store.UpdateExchange(txCtx, ex)
		if err != nil {
			return err
		}
		if lock, lErr := s.store.FindLockByExchangeID(txCtx, ex.ID); lErr == nil && lock.Status == models.BalanceLockActive {
			if _, err := s.store.UpdateLockStatus(txCtx, lock.ID, models.BalanceLockReleased); err != nil {
				return err
			}
		}
		expired = updated
		return nil
	})
	return expired, err
}

// --- Retrieval & Configurations ---

func (s *Service) Get(ctx context.Context, creatorID, exchangeID string) (*models.BarterExchange, error) {
	ex, err := s.store.FindByID(ctx, exchangeID)
	if err != nil {
		return nil, err
	}
	if err := s.requireParticipantCreator(ctx, creatorID, ex); err != nil {
		return nil, err
	}
	return ex, nil
}

func (s *Service) List(ctx context.Context, creatorID string, filter barterrepo.ExchangeFilter) (*repositories.PaginationDTO[*models.BarterExchange], error) {
	if filter.DomainID != "" {
		if _, err := s.requireDomainOwner(ctx, creatorID, filter.DomainID); err != nil {
			return nil, err
		}
	} else if filter.RequestingDomainID != "" {
		if _, err := s.requireDomainOwner(ctx, creatorID, filter.RequestingDomainID); err != nil {
			return nil, err
		}
	} else if filter.PurchasingDomainID != "" {
		if _, err := s.requireDomainOwner(ctx, creatorID, filter.PurchasingDomainID); err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("%w: domain_id, requesting_domain_id, or purchasing_domain_id is required", models.ErrValidation)
	}
	return s.store.FindByFilter(ctx, filter)
}

func (s *Service) GetCallInEligibility(ctx context.Context, creatorID, exchangeID string) (*CallInEligibility, error) {
	ex, err := s.Get(ctx, creatorID, exchangeID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if ex.Status != models.BarterStatusReadyForCallIn {
		return &CallInEligibility{BarterExchangeID: ex.ID, Eligible: false, Status: ex.Status, Reason: "status is " + string(ex.Status), ExpiresAt: ex.ExpiresAt}, nil
	}
	if ex.ExpiresAt != nil && !now.Before(*ex.ExpiresAt) {
		return &CallInEligibility{BarterExchangeID: ex.ID, Eligible: false, Status: models.BarterStatusExpired, Reason: "ttl deadline passed", ExpiresAt: ex.ExpiresAt}, nil
	}
	return &CallInEligibility{BarterExchangeID: ex.ID, Eligible: true, Status: ex.Status, ExpiresAt: ex.ExpiresAt}, nil
}

func (s *Service) GetPreparationStatus(ctx context.Context, creatorID, exchangeID string) (*PreparationStatus, error) {
	ex, err := s.Get(ctx, creatorID, exchangeID)
	if err != nil {
		return nil, err
	}
	obs, err := s.store.ListObligationsByExchange(ctx, ex.ID)
	if err != nil {
		return nil, err
	}
	var ppObs []models.BarterObligation
	for _, ob := range obs {
		if ob.ObligationType == models.ObligationTypePositionPurchasing {
			ppObs = append(ppObs, ob)
		}
	}
	return &PreparationStatus{
		BarterExchangeID:           ex.ID,
		Status:                     ex.Status,
		PreparationStartedAt:       ex.PreparationStartedAt,
		PreparationCompletedAt:     ex.PreparationCompletedAt,
		PreparationFailureReason:   ex.PreparationFailureReason,
		PositionPurchasingOutcomes: ppObs,
	}, nil
}

func (s *Service) ListReservations(ctx context.Context, creatorID, exchangeID string) ([]models.BarterReservation, error) {
	ex, err := s.Get(ctx, creatorID, exchangeID)
	if err != nil {
		return nil, err
	}
	return s.store.ListReservationsByExchange(ctx, ex.ID)
}

func (s *Service) ListObligations(ctx context.Context, creatorID, exchangeID string) ([]models.BarterObligation, error) {
	ex, err := s.Get(ctx, creatorID, exchangeID)
	if err != nil {
		return nil, err
	}
	return s.store.ListObligationsByExchange(ctx, ex.ID)
}

func (s *Service) ListCallInAttempts(ctx context.Context, creatorID, exchangeID string) ([]models.BarterCallInAttempt, error) {
	ex, err := s.Get(ctx, creatorID, exchangeID)
	if err != nil {
		return nil, err
	}
	return s.store.ListCallInAttempts(ctx, ex.ID)
}

func (s *Service) GetPlatformDefaults(ctx context.Context) (*models.BarterPlatformDefaults, error) {
	return s.store.GetPlatformDefaults(ctx)
}

func (s *Service) UpdatePlatformDefaults(ctx context.Context, def *models.BarterPlatformDefaults) (*models.BarterPlatformDefaults, error) {
	if def.PreparationTimeoutSeconds <= 0 || def.MinTTLSeconds <= 0 || def.DefaultTTLSeconds < def.MinTTLSeconds || def.MaxTTLSeconds < def.DefaultTTLSeconds || def.DefaultMaxRetries < 0 {
		return nil, fmt.Errorf("%w: invalid platform defaults boundaries", models.ErrValidation)
	}
	return s.store.UpdatePlatformDefaults(ctx, def)
}

func (s *Service) UpsertWalletBalancingConfig(ctx context.Context, creatorID, integrationID, domainID string, enabled, defaultBalancing bool, rules []models.WalletBalancingRule) (*models.BarterWalletBalancingConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	return s.store.UpsertWalletBalancingConfig(ctx, &models.BarterWalletBalancingConfig{
		ID: uuid.NewString(), IntegrationID: integrationID, DomainID: domainID,
		Enabled: enabled, DefaultBalancing: defaultBalancing, Rules: rules,
	})
}

func (s *Service) GetWalletBalancingConfig(ctx context.Context, creatorID, integrationID, domainID string) (*models.BarterWalletBalancingConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	return s.store.FindWalletBalancingConfig(ctx, integrationID, domainID)
}

func (s *Service) UpsertPositionPurchasingConfig(ctx context.Context, creatorID, integrationID, purchasingDomainID, sellingDomainID string, enabled bool, rules []models.PositionPurchaseRule) (*models.BarterPositionPurchasingConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, purchasingDomainID); err != nil {
		return nil, err
	}
	return s.store.UpsertPositionPurchasingConfig(ctx, &models.BarterPositionPurchasingConfig{
		ID: uuid.NewString(), IntegrationID: integrationID, PurchasingDomainID: purchasingDomainID,
		SellingDomainID: sellingDomainID, Enabled: enabled, Rules: rules,
	})
}

func (s *Service) GetPositionPurchasingConfig(ctx context.Context, creatorID, integrationID, purchasingDomainID, sellingDomainID string) (*models.BarterPositionPurchasingConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, purchasingDomainID); err != nil {
		return nil, err
	}
	return s.store.FindPositionPurchasingConfig(ctx, integrationID, purchasingDomainID, sellingDomainID)
}

func (s *Service) UpsertAutoCallInConfig(ctx context.Context, creatorID, integrationID, domainID string, enabled bool, retryIntervals []int64, maxRetries int) (*models.BarterAutoCallInConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	if maxRetries < 0 {
		return nil, fmt.Errorf("%w: max_retries must be non-negative", models.ErrValidation)
	}
	return s.store.UpsertAutoCallInConfig(ctx, &models.BarterAutoCallInConfig{
		ID: uuid.NewString(), IntegrationID: integrationID, DomainID: domainID,
		Enabled: enabled, RetryIntervalsSeconds: retryIntervals, MaxRetries: maxRetries,
	})
}

func (s *Service) GetAutoCallInConfig(ctx context.Context, creatorID, integrationID, domainID string) (*models.BarterAutoCallInConfig, error) {
	if _, err := s.requireDomainOwner(ctx, creatorID, domainID); err != nil {
		return nil, err
	}
	return s.store.FindAutoCallInConfig(ctx, integrationID, domainID)
}

func (s *Service) resolveExchangeDomains(ctx context.Context, creatorID string, integ *models.LocalizationIntegration, reqDomInput string) (reqDomID, purDomID string, allowed bool, err error) {
	dA, err := s.domains.FindByID(ctx, integ.DomainAID)
	if err != nil {
		return "", "", false, err
	}
	dB, err := s.domains.FindByID(ctx, integ.DomainBID)
	if err != nil {
		return "", "", false, err
	}

	if reqDomInput != "" {
		switch reqDomInput {
		case integ.DomainAID:
			if dA.CreatorID != creatorID {
				return "", "", false, fmt.Errorf("%w: creator does not own requesting domain", models.ErrForbidden)
			}
			return integ.DomainAID, integ.DomainBID, integ.AllowAToB, nil
		case integ.DomainBID:
			if dB.CreatorID != creatorID {
				return "", "", false, fmt.Errorf("%w: creator does not own requesting domain", models.ErrForbidden)
			}
			return integ.DomainBID, integ.DomainAID, integ.AllowBToA, nil
		default:
			return "", "", false, fmt.Errorf("%w: requesting_domain_id is not part of integration", models.ErrForbidden)
		}
	}

	ownsA := dA.CreatorID == creatorID
	ownsB := dB.CreatorID == creatorID
	if ownsA && !ownsB {
		return integ.DomainAID, integ.DomainBID, integ.AllowAToB, nil
	}
	if ownsB && !ownsA {
		return integ.DomainBID, integ.DomainAID, integ.AllowBToA, nil
	}
	if ownsA && ownsB {
		return "", "", false, fmt.Errorf("%w: requesting_domain_id is required when creator owns both domains", models.ErrValidation)
	}
	return "", "", false, fmt.Errorf("%w: creator does not own either participating domain", models.ErrForbidden)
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

func (s *Service) requireParticipantCreator(ctx context.Context, creatorID string, ex *models.BarterExchange) error {
	dA, errA := s.domains.FindByID(ctx, ex.RequestingDomainID)
	dB, errB := s.domains.FindByID(ctx, ex.PurchasingDomainID)
	if (errA == nil && dA.CreatorID == creatorID) || (errB == nil && dB.CreatorID == creatorID) {
		return nil
	}
	return fmt.Errorf("%w: barter exchange does not belong to creator's domains", models.ErrForbidden)
}

func (s *Service) findOptionalWBConfig(ctx context.Context, integID, domID string) (*models.BarterWalletBalancingConfig, error) {
	cfg, err := s.store.FindWalletBalancingConfig(ctx, integID, domID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	return cfg, err
}

func (s *Service) findOptionalPPConfig(ctx context.Context, integID, purDomID, sellDomID string) (*models.BarterPositionPurchasingConfig, error) {
	cfg, err := s.store.FindPositionPurchasingConfig(ctx, integID, purDomID, sellDomID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	return cfg, err
}

func (s *Service) findOptionalLocPurchConfig(ctx context.Context, integID, purDomID, sellDomID string) (*models.LocalizationPurchasingConfig, error) {
	cfg, err := s.locStore.FindPurchasingConfig(ctx, integID, purDomID, sellDomID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	return cfg, err
}

func (s *Service) findOptionalAutoCallInConfig(ctx context.Context, integID, domID string) (*models.BarterAutoCallInConfig, error) {
	cfg, err := s.store.FindAutoCallInConfig(ctx, integID, domID)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	return cfg, err
}
