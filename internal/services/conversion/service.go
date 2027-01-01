package conversion

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/providers"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/storage/repositories"
	convrepo "wallet-base/internal/storage/repositories/conversion"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
)

func init() {
	// Preserve high precision for non-terminating decimal divisions without arbitrary truncation.
	if decimal.DivisionPrecision < 32 {
		decimal.DivisionPrecision = 32
	}
}

// ConversionFailedError is returned when all provider trials fail and an immutable
// failed Conversion record has been persisted.
type ConversionFailedError struct {
	Conversion *models.Conversion
}

func (e *ConversionFailedError) Error() string {
	if e.Conversion != nil {
		return fmt.Sprintf("conversion failed (conversion_id=%s): %s", e.Conversion.ID, e.Conversion.FailureReason)
	}
	return "conversion failed"
}

func (e *ConversionFailedError) Unwrap() error {
	return models.ErrConflict
}

// ConvertInput defines parameters for a synchronous Conversion request.
type ConvertInput struct {
	SourceType          models.ConversionValueKind `json:"source_type"`
	SourceID            string                     `json:"source_id"`
	SourceAmount        string                     `json:"source_amount"`
	DestinationType     models.ConversionValueKind `json:"destination_type"`
	DestinationID       string                     `json:"destination_id"`
	DomainContextID     string                     `json:"domain_context_id"`
	ProviderPreferences []string                   `json:"provider_preferences"`
}

// UpsertProviderInput defines parameters for registering or updating a supported provider.
type UpsertProviderInput struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	Supported         bool   `json:"supported"`
	MaxRateAgeSeconds int64  `json:"max_rate_age_seconds"`
}

// Service manages Conversion execution, provider preferences, trials, and performance.
type Service struct {
	store        convrepo.ConversionStore
	valueUnits   vurepo.ValueUnitStore
	customValues cvrepo.CustomValueStore
	domains      domrepo.DomainStore
	registry     *providers.ProviderRegistry
	txMgr        repositories.TxManager
	audit        *audit.Service
}

// NewService creates a new conversion Service.
func NewService(
	store convrepo.ConversionStore,
	valueUnits vurepo.ValueUnitStore,
	customValues cvrepo.CustomValueStore,
	domains domrepo.DomainStore,
	registry *providers.ProviderRegistry,
	txMgr repositories.TxManager,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		store:        store,
		valueUnits:   valueUnits,
		customValues: customValues,
		domains:      domains,
		registry:     registry,
		txMgr:        txMgr,
		audit:        auditSvc,
	}
}

type resolvedUnit struct {
	kind          models.ConversionValueKind
	id            string
	code          string
	backingUnit   *models.ValueUnit
	backingFactor decimal.Decimal
}

// Convert executes a synchronous conversion using immutable valuation contracts and provider fallback.
func (s *Service) Convert(ctx context.Context, creatorID string, in ConvertInput) (*models.Conversion, error) {
	if err := validateConvertInput(in); err != nil {
		return nil, err
	}
	srcAmount, _ := decimal.NewFromString(strings.TrimSpace(in.SourceAmount))

	src, err := s.resolveUnit(ctx, in.SourceType, strings.TrimSpace(in.SourceID), "source")
	if err != nil {
		return nil, err
	}
	dest, err := s.resolveUnit(ctx, in.DestinationType, strings.TrimSpace(in.DestinationID), "destination")
	if err != nil {
		return nil, err
	}

	var domCtxID *string
	if d := strings.TrimSpace(in.DomainContextID); d != "" {
		domCtxID = &d
	}

	srcBackingAmount := srcAmount.Mul(src.backingFactor)
	if src.backingUnit.ID == dest.backingUnit.ID {
		return s.completeSameBackingConversion(ctx, creatorID, src, dest, srcAmount, srcBackingAmount, domCtxID)
	}

	prefs, err := s.resolvePreferences(ctx, domCtxID, in.ProviderPreferences)
	if err != nil {
		return nil, err
	}

	trials, usedProvider, appliedRate, rateTS := s.executeProviderTrials(ctx, prefs, src.backingUnit.Code, dest.backingUnit.Code)

	dto := convrepo.SaveConversionDTO{
		ID:                       uuid.NewString(),
		CreatorID:                creatorID,
		SourceType:               src.kind,
		SourceID:                 src.id,
		SourceCode:               src.code,
		SourceAmount:             srcAmount,
		DestinationType:          dest.kind,
		DestinationID:            dest.id,
		DestinationCode:          dest.code,
		SourceBackingValueUnitID: src.backingUnit.ID,
		SourceBackingAmount:      &srcBackingAmount,
		DestBackingValueUnitID:   dest.backingUnit.ID,
		DomainContextID:          domCtxID,
		CapturedPreferences:      prefs,
	}

	if appliedRate != nil {
		destBackingAmount := srcBackingAmount.Mul(*appliedRate)
		destAmount := destBackingAmount.Div(dest.backingFactor)
		dto.DestBackingAmount = &destBackingAmount
		dto.DestinationAmount = &destAmount
		dto.ProviderUsed = usedProvider
		dto.AppliedRate = appliedRate
		dto.ProviderRateTimestamp = rateTS
		dto.Status = models.ConversionStatusSucceeded
	} else {
		dto.Status = models.ConversionStatusFailed
		dto.FailureReason = "all conversion providers failed to return a valid rate"
	}

	var saved *models.Conversion
	if err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		c, err := s.store.SaveWithTrials(txCtx, dto, trials)
		if err != nil {
			return err
		}
		saved = c
		if s.audit != nil {
			op := "conversion.succeeded"
			if c.Status == models.ConversionStatusFailed {
				op = "conversion.failed"
			}
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     domCtxID,
				ResourceType: "conversion",
				ResourceID:   &c.ID,
				Operation:    op,
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata:     map[string]any{"source_code": c.SourceCode, "destination_code": c.DestinationCode, "status": c.Status},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	if saved.Status == models.ConversionStatusFailed {
		return nil, &ConversionFailedError{Conversion: saved}
	}
	return saved, nil
}

func (s *Service) completeSameBackingConversion(
	ctx context.Context,
	creatorID string,
	src, dest *resolvedUnit,
	srcAmount, srcBackingAmount decimal.Decimal,
	domCtxID *string,
) (*models.Conversion, error) {
	rate := decimal.NewFromInt(1)
	destBackingAmount := srcBackingAmount
	destAmount := destBackingAmount.Div(dest.backingFactor)

	dto := convrepo.SaveConversionDTO{
		ID:                       uuid.NewString(),
		CreatorID:                creatorID,
		SourceType:               src.kind,
		SourceID:                 src.id,
		SourceCode:               src.code,
		SourceAmount:             srcAmount,
		DestinationType:          dest.kind,
		DestinationID:            dest.id,
		DestinationCode:          dest.code,
		DestinationAmount:        &destAmount,
		SourceBackingValueUnitID: src.backingUnit.ID,
		SourceBackingAmount:      &srcBackingAmount,
		DestBackingValueUnitID:   dest.backingUnit.ID,
		DestBackingAmount:        &destBackingAmount,
		DomainContextID:          domCtxID,
		CapturedPreferences:      []string{},
		ProviderUsed:             "valuation_contract",
		AppliedRate:              &rate,
		Status:                   models.ConversionStatusSucceeded,
	}

	var saved *models.Conversion
	if err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		c, err := s.store.SaveWithTrials(txCtx, dto, nil)
		if err != nil {
			return err
		}
		saved = c
		return nil
	}); err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *Service) executeProviderTrials(
	ctx context.Context,
	prefs []string,
	fromCode, toCode string,
) (trials []convrepo.SaveTrialDTO, usedProvider string, appliedRate *decimal.Decimal, rateTS *time.Time) {
	trials = make([]convrepo.SaveTrialDTO, 0, len(prefs))
	for i, code := range prefs {
		order := i + 1
		now := time.Now().UTC()

		prov, err := s.store.FindProviderByCode(ctx, code)
		if err != nil || !prov.Supported {
			trials = append(trials, convrepo.SaveTrialDTO{
				ID:              uuid.NewString(),
				ProviderCode:    code,
				PreferenceOrder: order,
				Outcome:         models.TrialOutcomeFailed,
				FailureReason:   "provider is not supported",
				TrialTimestamp:  now,
			})
			continue
		}

		adapter, ok := s.registry.Get(code)
		if !ok {
			trials = append(trials, convrepo.SaveTrialDTO{
				ID:              uuid.NewString(),
				ProviderCode:    code,
				PreferenceOrder: order,
				Outcome:         models.TrialOutcomeFailed,
				FailureReason:   "provider adapter unavailable",
				TrialTimestamp:  now,
			})
			continue
		}

		quote, quoteErr := adapter.GetRate(ctx, fromCode, toCode)
		if quoteErr != nil {
			trials = append(trials, convrepo.SaveTrialDTO{
				ID:              uuid.NewString(),
				ProviderCode:    code,
				PreferenceOrder: order,
				Outcome:         models.TrialOutcomeFailed,
				FailureReason:   quoteErr.Error(),
				TrialTimestamp:  now,
			})
			continue
		}

		if !quote.Rate.GreaterThan(decimal.Zero) || quote.Timestamp.IsZero() {
			trials = append(trials, convrepo.SaveTrialDTO{
				ID:                    uuid.NewString(),
				ProviderCode:          code,
				PreferenceOrder:       order,
				Outcome:               models.TrialOutcomeFailed,
				FailureReason:         "invalid provider rate or missing timestamp",
				ReturnedRate:          &quote.Rate,
				ProviderRateTimestamp: &quote.Timestamp,
				ResponseMetadata:      quote.Metadata,
				TrialTimestamp:        now,
			})
			continue
		}

		age := now.Sub(quote.Timestamp)
		if age > time.Duration(prov.MaxRateAgeSeconds)*time.Second {
			trials = append(trials, convrepo.SaveTrialDTO{
				ID:                    uuid.NewString(),
				ProviderCode:          code,
				PreferenceOrder:       order,
				Outcome:               models.TrialOutcomeFailed,
				FailureReason:         fmt.Sprintf("stale provider rate (age %s exceeds max %ds)", age.Round(time.Second), prov.MaxRateAgeSeconds),
				ReturnedRate:          &quote.Rate,
				ProviderRateTimestamp: &quote.Timestamp,
				ResponseMetadata:      quote.Metadata,
				TrialTimestamp:        now,
			})
			continue
		}

		r := quote.Rate
		ts := quote.Timestamp
		trials = append(trials, convrepo.SaveTrialDTO{
			ID:                    uuid.NewString(),
			ProviderCode:          code,
			PreferenceOrder:       order,
			Outcome:               models.TrialOutcomeSucceeded,
			ReturnedRate:          &r,
			ProviderRateTimestamp: &ts,
			ResponseMetadata:      quote.Metadata,
			TrialTimestamp:        now,
		})
		return trials, code, &r, &ts
	}
	return trials, "", nil, nil
}

func validateConvertInput(in ConvertInput) error {
	verrs := &models.ValidationErrors{}
	if !in.SourceType.IsValid() {
		verrs.Add("source_type", "invalid", "source_type must be 'value_unit' or 'custom_value'")
	}
	if strings.TrimSpace(in.SourceID) == "" {
		verrs.Add("source_id", "required", "source_id is required")
	}
	if !in.DestinationType.IsValid() {
		verrs.Add("destination_type", "invalid", "destination_type must be 'value_unit' or 'custom_value'")
	}
	if strings.TrimSpace(in.DestinationID) == "" {
		verrs.Add("destination_id", "required", "destination_id is required")
	}
	amt, err := decimal.NewFromString(strings.TrimSpace(in.SourceAmount))
	if strings.TrimSpace(in.SourceAmount) == "" || err != nil || !amt.GreaterThan(decimal.Zero) {
		verrs.Add("source_amount", "invalid", "source_amount must be a strictly positive decimal")
	}
	if in.SourceType == in.DestinationType && strings.TrimSpace(in.SourceID) != "" && strings.TrimSpace(in.SourceID) == strings.TrimSpace(in.DestinationID) {
		verrs.Add("destination_id", "invalid", "source and destination cannot be identical")
	}
	if strings.TrimSpace(in.DomainContextID) != "" && len(in.ProviderPreferences) > 0 {
		verrs.Add("provider_preferences", "conflict", "domain_context_id and provider_preferences are mutually exclusive")
	}
	if verrs.HasErrors() {
		return verrs
	}
	return nil
}

func (s *Service) resolveUnit(ctx context.Context, kind models.ConversionValueKind, id, label string) (*resolvedUnit, error) {
	switch kind {
	case models.ConversionValueKindValueUnit:
		vu, err := s.valueUnits.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return nil, fmt.Errorf("%w: %s value unit not found", models.ErrValidation, label)
			}
			return nil, err
		}
		if vu.Status != models.ValueUnitStatusActive {
			return nil, fmt.Errorf("%w: %s value unit is not active", models.ErrConflict, label)
		}
		return &resolvedUnit{
			kind:          kind,
			id:            vu.ID,
			code:          vu.Code,
			backingUnit:   vu,
			backingFactor: decimal.NewFromInt(1),
		}, nil
	case models.ConversionValueKindCustomValue:
		cv, err := s.customValues.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return nil, fmt.Errorf("%w: %s custom value not found", models.ErrValidation, label)
			}
			return nil, err
		}
		if cv.Status != models.CustomValueStatusActive {
			return nil, fmt.Errorf("%w: %s custom value is not active", models.ErrConflict, label)
		}
		vu, err := s.valueUnits.FindByID(ctx, cv.BackingValueUnitID)
		if err != nil {
			return nil, err
		}
		return &resolvedUnit{
			kind:          kind,
			id:            cv.ID,
			code:          cv.Code,
			backingUnit:   vu,
			backingFactor: cv.BackingAmount,
		}, nil
	default:
		return nil, fmt.Errorf("%w: invalid %s type", models.ErrValidation, label)
	}
}

func (s *Service) resolvePreferences(ctx context.Context, domCtxID *string, reqPrefs []string) ([]string, error) {
	if domCtxID != nil {
		if _, err := s.domains.FindByID(ctx, *domCtxID); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return nil, fmt.Errorf("%w: domain_context_id not found", models.ErrValidation)
			}
			return nil, err
		}
		prefs, err := s.store.GetDomainPreferences(ctx, *domCtxID)
		if err != nil {
			return nil, err
		}
		if len(prefs) == 0 {
			return nil, fmt.Errorf("%w: domain has no configured conversion provider preferences", models.ErrConflict)
		}
		return prefs, nil
	}

	if len(reqPrefs) > 0 {
		normalized, err := s.validateProviderList(ctx, reqPrefs)
		if err != nil {
			return nil, err
		}
		return normalized, nil
	}

	prefs, err := s.store.GetPlatformPreferences(ctx)
	if err != nil {
		return nil, err
	}
	if len(prefs) == 0 {
		return nil, fmt.Errorf("%w: no platform default conversion providers configured", models.ErrConflict)
	}
	return prefs, nil
}

func (s *Service) validateProviderList(ctx context.Context, raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: provider list must contain at least one provider", models.ErrValidation)
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		code := strings.ToLower(strings.TrimSpace(c))
		if code == "" {
			return nil, fmt.Errorf("%w: provider code cannot be empty", models.ErrValidation)
		}
		if _, dup := seen[code]; dup {
			return nil, fmt.Errorf("%w: duplicate provider code %q", models.ErrValidation, code)
		}
		seen[code] = struct{}{}

		prov, err := s.store.FindProviderByCode(ctx, code)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				return nil, fmt.Errorf("%w: unsupported provider %q", models.ErrValidation, code)
			}
			return nil, err
		}
		if !prov.Supported {
			return nil, fmt.Errorf("%w: provider %q is not currently supported", models.ErrConflict, code)
		}
		out = append(out, code)
	}
	return out, nil
}

// Get retrieves a Conversion by ID owned by creatorID.
func (s *Service) Get(ctx context.Context, creatorID, conversionID string) (*models.Conversion, error) {
	if strings.TrimSpace(conversionID) == "" {
		return nil, fmt.Errorf("%w: conversion_id is required", models.ErrValidation)
	}
	c, err := s.store.FindByID(ctx, conversionID)
	if err != nil {
		return nil, err
	}
	if c.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: conversion does not belong to creator", models.ErrForbidden)
	}
	return c, nil
}

// List retrieves Conversions owned by creatorID matching the filter.
func (s *Service) List(ctx context.Context, creatorID string, filter convrepo.ConversionFilter) (*repositories.PaginationDTO[*models.Conversion], error) {
	filter.CreatorID = creatorID
	return s.store.FindByFilter(ctx, filter)
}

// GetTrials retrieves provider trials for a Conversion owned by creatorID.
func (s *Service) GetTrials(ctx context.Context, creatorID, conversionID string) ([]models.ConversionProviderTrial, error) {
	c, err := s.Get(ctx, creatorID, conversionID)
	if err != nil {
		return nil, err
	}
	return c.Trials, nil
}

// ListTrialsByProvider retrieves immutable trial history filtered by provider.
func (s *Service) ListTrialsByProvider(ctx context.Context, filter convrepo.TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error) {
	return s.store.FindTrialsByFilter(ctx, filter)
}

// GetProviderPerformance derives reliability metrics from immutable trial records.
func (s *Service) GetProviderPerformance(ctx context.Context, providerCode string) ([]models.ProviderPerformance, error) {
	return s.store.GetProviderPerformance(ctx, providerCode)
}

// UpsertProvider registers or updates a platform-managed conversion provider.
func (s *Service) UpsertProvider(ctx context.Context, actorID string, in UpsertProviderInput) (*models.ConversionProvider, error) {
	code := strings.ToLower(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("%w: code and name are required", models.ErrValidation)
	}
	maxAge := in.MaxRateAgeSeconds
	if maxAge <= 0 {
		maxAge = 300
	}

	var saved *models.ConversionProvider
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		p, err := s.store.UpsertProvider(txCtx, convrepo.SaveProviderDTO{
			ID:                uuid.NewString(),
			Code:              code,
			Name:              name,
			Supported:         in.Supported,
			MaxRateAgeSeconds: maxAge,
		})
		if err != nil {
			return err
		}
		saved = p
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				ResourceType: "conversion_provider",
				ResourceID:   &p.ID,
				Operation:    "conversion_provider.upserted",
				ActorType:    "platform_admin",
				ActorID:      actorID,
				Metadata:     map[string]any{"code": p.Code, "supported": p.Supported},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

// SetProviderSupported enables or withdraws platform support for a provider.
func (s *Service) SetProviderSupported(ctx context.Context, actorID, code string, supported bool) (*models.ConversionProvider, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return nil, fmt.Errorf("%w: code is required", models.ErrValidation)
	}
	var updated *models.ConversionProvider
	err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		p, err := s.store.SetProviderSupported(txCtx, code, supported)
		if err != nil {
			return err
		}
		updated = p
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				ResourceType: "conversion_provider",
				ResourceID:   &p.ID,
				Operation:    "conversion_provider.support_updated",
				ActorType:    "platform_admin",
				ActorID:      actorID,
				Metadata:     map[string]any{"code": p.Code, "supported": supported},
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

// ListProviders returns platform conversion providers.
func (s *Service) ListProviders(ctx context.Context, supportedOnly bool) ([]models.ConversionProvider, error) {
	return s.store.ListProviders(ctx, supportedOnly)
}

// GetPlatformPreferences returns the platform default ordered provider list.
func (s *Service) GetPlatformPreferences(ctx context.Context) ([]string, error) {
	return s.store.GetPlatformPreferences(ctx)
}

// UpdatePlatformPreferences replaces the platform default ordered provider list.
func (s *Service) UpdatePlatformPreferences(ctx context.Context, actorID string, providerCodes []string) ([]string, error) {
	normalized, err := s.validateProviderList(ctx, providerCodes)
	if err != nil {
		return nil, err
	}
	if err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		if err := s.store.ReplacePlatformPreferences(txCtx, normalized); err != nil {
			return err
		}
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				ResourceType: "platform_conversion_preferences",
				Operation:    "platform_conversion_preferences.updated",
				ActorType:    "platform_admin",
				ActorID:      actorID,
				Metadata:     map[string]any{"providers": normalized},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return normalized, nil
}

// GetDomainPreferences returns the ordered provider preferences for a Domain owned by creatorID.
func (s *Service) GetDomainPreferences(ctx context.Context, creatorID, domainID string) ([]string, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}
	dom, err := s.domains.FindByID(ctx, domainID)
	if err != nil {
		return nil, err
	}
	if dom.CreatorID != creatorID {
		return nil, fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
	}
	return s.store.GetDomainPreferences(ctx, dom.ID)
}

// UpdateDomainPreferences replaces the ordered provider preferences for a Domain owned by creatorID.
func (s *Service) UpdateDomainPreferences(ctx context.Context, creatorID, domainID string, providerCodes []string) ([]string, error) {
	if strings.TrimSpace(domainID) == "" {
		return nil, fmt.Errorf("%w: domain_id is required", models.ErrValidation)
	}
	normalized, err := s.validateProviderList(ctx, providerCodes)
	if err != nil {
		return nil, err
	}
	if err := s.txMgr.RunInTx(ctx, func(txCtx context.Context) error {
		dom, err := s.domains.FindByID(txCtx, domainID)
		if err != nil {
			return err
		}
		if dom.CreatorID != creatorID {
			return fmt.Errorf("%w: domain does not belong to creator", models.ErrForbidden)
		}
		if err := s.store.ReplaceDomainPreferences(txCtx, dom.ID, normalized); err != nil {
			return err
		}
		if s.audit != nil {
			if _, err := s.audit.Record(txCtx, audit.RecordInput{
				CreatorID:    &creatorID,
				DomainID:     &dom.ID,
				ResourceType: "domain_conversion_preferences",
				ResourceID:   &dom.ID,
				Operation:    "domain_conversion_preferences.updated",
				ActorType:    "creator",
				ActorID:      creatorID,
				Metadata:     map[string]any{"providers": normalized},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return normalized, nil
}
