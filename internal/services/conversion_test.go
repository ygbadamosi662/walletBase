package services_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/providers"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/creator"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/storage/repositories"
	convrepo "wallet-base/internal/storage/repositories/conversion"
)

type stubRateProvider struct {
	mu    sync.Mutex
	quote providers.RateQuote
	err   error
	calls int
}

func (s *stubRateProvider) GetRate(_ context.Context, _, _ string) (providers.RateQuote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		return providers.RateQuote{}, s.err
	}
	return s.quote, nil
}

type memConvStore struct {
	mu          sync.Mutex
	providers   map[string]models.ConversionProvider
	platform    []string
	domainPrefs map[string][]string
	conversions map[string]models.Conversion
	trials      map[string][]models.ConversionProviderTrial
}

func newMemConvStore() *memConvStore {
	return &memConvStore{
		providers:   make(map[string]models.ConversionProvider),
		domainPrefs: make(map[string][]string),
		conversions: make(map[string]models.Conversion),
		trials:      make(map[string][]models.ConversionProviderTrial),
	}
}

func (s *memConvStore) Save(ctx context.Context, dto convrepo.SaveConversionDTO) (*models.Conversion, error) {
	return s.SaveWithTrials(ctx, dto, nil)
}

func (s *memConvStore) SaveWithTrials(_ context.Context, dto convrepo.SaveConversionDTO, trials []convrepo.SaveTrialDTO) (*models.Conversion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	c := models.Conversion{
		ID:                       dto.ID,
		CreatorID:                dto.CreatorID,
		SourceType:               dto.SourceType,
		SourceID:                 dto.SourceID,
		SourceCode:               dto.SourceCode,
		SourceAmount:             dto.SourceAmount,
		DestinationType:          dto.DestinationType,
		DestinationID:            dto.DestinationID,
		DestinationCode:          dto.DestinationCode,
		DestinationAmount:        dto.DestinationAmount,
		SourceBackingValueUnitID: dto.SourceBackingValueUnitID,
		SourceBackingAmount:      dto.SourceBackingAmount,
		DestBackingValueUnitID:   dto.DestBackingValueUnitID,
		DestBackingAmount:        dto.DestBackingAmount,
		DomainContextID:          dto.DomainContextID,
		CapturedPreferences:      append([]string(nil), dto.CapturedPreferences...),
		ProviderUsed:             dto.ProviderUsed,
		AppliedRate:              dto.AppliedRate,
		ProviderRateTimestamp:    dto.ProviderRateTimestamp,
		Status:                   dto.Status,
		FailureReason:            dto.FailureReason,
		CreatedAt:                now,
	}
	var savedTrials []models.ConversionProviderTrial
	for _, t := range trials {
		tr := models.ConversionProviderTrial{
			ID: t.ID, ConversionID: c.ID, ProviderCode: t.ProviderCode,
			PreferenceOrder: t.PreferenceOrder, Outcome: t.Outcome,
			FailureReason: t.FailureReason, ReturnedRate: t.ReturnedRate,
			ProviderRateTimestamp: t.ProviderRateTimestamp,
			ResponseMetadata:      t.ResponseMetadata, TrialTimestamp: t.TrialTimestamp,
		}
		savedTrials = append(savedTrials, tr)
	}
	c.Trials = savedTrials
	s.conversions[c.ID] = c
	s.trials[c.ID] = savedTrials
	return &c, nil
}

func (s *memConvStore) FindByID(_ context.Context, id string) (*models.Conversion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.conversions[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := c
	return &cp, nil
}

func (s *memConvStore) FindByFilter(_ context.Context, filter convrepo.ConversionFilter) (*repositories.PaginationDTO[*models.Conversion], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*models.Conversion
	for _, c := range s.conversions {
		if filter.CreatorID != "" && c.CreatorID != filter.CreatorID {
			continue
		}
		if filter.Status != nil && c.Status != *filter.Status {
			continue
		}
		cp := c
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.Conversion]{
		Items: out,
		Meta:  repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}

func (s *memConvStore) Update(context.Context, convrepo.SaveConversionDTO) error { return nil }
func (s *memConvStore) Delete(context.Context, string) error                 { return nil }

func (s *memConvStore) FindTrialsByConversionID(_ context.Context, conversionID string) ([]models.ConversionProviderTrial, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.ConversionProviderTrial(nil), s.trials[conversionID]...), nil
}

func (s *memConvStore) FindTrialsByFilter(_ context.Context, filter convrepo.TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*models.ConversionProviderTrial
	for _, list := range s.trials {
		for _, t := range list {
			if filter.ProviderCode != "" && t.ProviderCode != filter.ProviderCode {
				continue
			}
			cp := t
			out = append(out, &cp)
		}
	}
	return &repositories.PaginationDTO[*models.ConversionProviderTrial]{
		Items: out,
		Meta:  repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}

func (s *memConvStore) GetProviderPerformance(_ context.Context, providerCode string) ([]models.ProviderPerformance, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	agg := make(map[string]*models.ProviderPerformance)
	for _, list := range s.trials {
		for _, t := range list {
			if providerCode != "" && t.ProviderCode != providerCode {
				continue
			}
			p, ok := agg[t.ProviderCode]
			if !ok {
				p = &models.ProviderPerformance{ProviderCode: t.ProviderCode}
				agg[t.ProviderCode] = p
			}
			p.TotalTrials++
			if t.Outcome == models.TrialOutcomeSucceeded {
				p.SucceededTrials++
			} else {
				p.FailedTrials++
			}
			ts := t.TrialTimestamp
			p.LastTrialAt = &ts
		}
	}
	var out []models.ProviderPerformance
	for _, p := range agg {
		if p.TotalTrials > 0 {
			p.SuccessRate = float64(p.SucceededTrials) / float64(p.TotalTrials)
		}
		out = append(out, *p)
	}
	return out, nil
}

func (s *memConvStore) UpsertProvider(_ context.Context, dto convrepo.SaveProviderDTO) (*models.ConversionProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	p := models.ConversionProvider{
		ID: dto.ID, Code: dto.Code, Name: dto.Name, Supported: dto.Supported,
		MaxRateAgeSeconds: dto.MaxRateAgeSeconds, CreatedAt: now, UpdatedAt: now,
	}
	s.providers[p.Code] = p
	return &p, nil
}

func (s *memConvStore) FindProviderByCode(_ context.Context, code string) (*models.ConversionProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.providers[code]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &p, nil
}

func (s *memConvStore) ListProviders(_ context.Context, supportedOnly bool) ([]models.ConversionProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []models.ConversionProvider
	for _, p := range s.providers {
		if supportedOnly && !p.Supported {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *memConvStore) SetProviderSupported(_ context.Context, code string, supported bool) (*models.ConversionProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.providers[code]
	if !ok {
		return nil, models.ErrNotFound
	}
	p.Supported = supported
	s.providers[code] = p
	return &p, nil
}

func (s *memConvStore) GetPlatformPreferences(context.Context) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.platform...), nil
}

func (s *memConvStore) ReplacePlatformPreferences(_ context.Context, codes []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.platform = append([]string(nil), codes...)
	return nil
}

func (s *memConvStore) GetDomainPreferences(_ context.Context, domainID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.domainPrefs[domainID]...), nil
}

func (s *memConvStore) ReplaceDomainPreferences(_ context.Context, domainID string, codes []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.domainPrefs[domainID] = append([]string(nil), codes...)
	return nil
}

type convTestSuite struct {
	m        *memStore
	convSt   *memConvStore
	registry *providers.ProviderRegistry
	cr       *creator.Service
	vu       *value_unit.Service
	cv       *custom_value.Service
	dom      *domain.Service
	conv     *conversion.Service
}

func newConvTestSuite() *convTestSuite {
	m := newMemStore()
	convSt := newMemConvStore()
	reg := providers.NewProviderRegistry()
	auditSvc := audit.NewService(&memAuditStore{m})
	vuSt := &memVUStore{m}
	cvSt := &memCVStore{m}
	domSt := &memDomStore{m}
	walSt := &memWalletStore{m}

	return &convTestSuite{
		m:        m,
		convSt:   convSt,
		registry: reg,
		cr:       creator.NewService(&memCreatorStore{m}, &memCredStore{m}, m, auditSvc),
		vu:       value_unit.NewService(vuSt, m, auditSvc),
		cv:       custom_value.NewService(cvSt, vuSt, domSt, walSt, m, auditSvc),
		dom:      domain.NewService(domSt, cvSt, walSt, m, auditSvc),
		conv:     conversion.NewService(convSt, vuSt, cvSt, domSt, reg, m, auditSvc),
	}
}

func TestConversionPairsContractsAndPrecision(t *testing.T) {
	ts := newConvTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	ngn, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "NGN", Name: "Naira", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	btc, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "BTC", Name: "Bitcoin", Category: models.ValueUnitCategoryCrypto, Decimals: 8})

	// RewardPoint = 0.50 USD, SameBacking = 3.00 USD, PlatformCredit = 5 NGN
	rp, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "RewardPoint", Name: "RP", BackingValueUnitID: usd.ID, BackingAmount: "0.50"})
	sb, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "SameBacking", Name: "SB", BackingValueUnitID: usd.ID, BackingAmount: "3"})
	pc, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "PlatformCredit", Name: "PC", BackingValueUnitID: ngn.ID, BackingAmount: "5"})

	// Domain created and then retired: active CustomValue must STILL be convertible!
	domA, _ := ts.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: rp.ID, Name: "Dom A"})
	_, _ = ts.dom.Retire(ctx, crA.ID, domA.ID)

	// Register provider p1: 1 USD = 1600 NGN
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "p1", Name: "P1", Supported: true, MaxRateAgeSeconds: 300})
	_, _ = ts.conv.UpdatePlatformPreferences(ctx, "admin", []string{"p1"})
	ts.registry.Register("p1", &stubRateProvider{
		quote: providers.RateQuote{Rate: decimal.NewFromInt(1600), Timestamp: time.Now().UTC()},
	})

	// 1. Custom -> Custom (different backing): 10 RP = 5 USD = 8000 NGN = 1600 PC
	c1, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: rp.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindCustomValue, DestinationID: pc.ID,
	})
	if err != nil {
		t.Fatalf("Custom->Custom failed: %v", err)
	}
	if !c1.DestinationAmount.Equal(decimal.NewFromInt(1600)) {
		t.Fatalf("expected 1600 PlatformCredit, got %s", c1.DestinationAmount.String())
	}

	// 2. Custom -> Custom (same backing) with repeating fraction: 1 RP (0.50 USD) -> 0.50 / 3 SB = 0.1666...
	c2, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: rp.ID, SourceAmount: "1",
		DestinationType: models.ConversionValueKindCustomValue, DestinationID: sb.ID,
	})
	if err != nil {
		t.Fatalf("Same-backing Custom->Custom failed: %v", err)
	}
	if len(c2.DestinationAmount.String()) < 20 {
		t.Fatalf("expected high-precision unrounded fraction, got %s", c2.DestinationAmount.String())
	}

	// 3. Custom -> Fiat, Fiat -> Custom, Fiat -> Fiat, Crypto -> Fiat
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: rp.ID, SourceAmount: "4",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
	}); err != nil {
		t.Fatalf("Custom->Fiat failed: %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "2",
		DestinationType: models.ConversionValueKindCustomValue, DestinationID: pc.ID,
	}); err != nil {
		t.Fatalf("Fiat->Custom failed: %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: btc.ID, SourceAmount: "0.01",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: usd.ID,
	}); err != nil {
		t.Fatalf("Crypto->Fiat failed: %v", err)
	}
}

func TestConversionValidationFallbackAndImmutableTrials(t *testing.T) {
	ts := newConvTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "USD", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	ngn, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "NGN", Name: "NGN", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	cvInactive, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "INACT", Name: "Inact", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	_, _ = ts.cv.Deactivate(ctx, crA.ID, cvInactive.ID)

	cvActive, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "ACT", Name: "Act", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	domA, _ := ts.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvActive.ID, Name: "Dom A"})

	// Validation rejections
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "0",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for 0 amount, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: usd.ID,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for identical source & dest, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: cvInactive.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for inactive custom value, got %v", err)
	}

	// Register providers: stale, failing, withdrawn, and healthy
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "stale_p", Name: "Stale", Supported: true, MaxRateAgeSeconds: 60})
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "err_p", Name: "Err", Supported: true, MaxRateAgeSeconds: 300})
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "withdrawn_p", Name: "Withdrawn", Supported: false, MaxRateAgeSeconds: 300})
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "good_p", Name: "Good", Supported: true, MaxRateAgeSeconds: 300})

	ts.registry.Register("stale_p", &stubRateProvider{
		quote: providers.RateQuote{Rate: decimal.NewFromInt(1500), Timestamp: time.Now().UTC().Add(-10 * time.Minute)},
	})
	ts.registry.Register("err_p", &stubRateProvider{err: fmt.Errorf("upstream timeout")})
	ts.registry.Register("good_p", &stubRateProvider{
		quote: providers.RateQuote{Rate: decimal.NewFromInt(1600), Timestamp: time.Now().UTC()},
	})

	// Empty domain preferences rejected
	if _, err := ts.conv.UpdateDomainPreferences(ctx, crA.ID, domA.ID, []string{}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty domain prefs, got %v", err)
	}
	// Unsupported provider rejected in domain prefs
	if _, err := ts.conv.UpdateDomainPreferences(ctx, crA.ID, domA.ID, []string{"withdrawn_p"}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for unsupported provider, got %v", err)
	}

	// Mutually exclusive domain_context_id and provider_preferences rejected
	_, _ = ts.conv.UpdateDomainPreferences(ctx, crA.ID, domA.ID, []string{"stale_p", "err_p", "good_p"})
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
		DomainContextID: domA.ID, ProviderPreferences: []string{"good_p"},
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for mutually exclusive domain_context_id & provider_preferences, got %v", err)
	}

	// Fallback: stale_p -> err_p -> good_p succeeds, all 3 trials recorded
	convRes, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
		DomainContextID: domA.ID,
	})
	if err != nil {
		t.Fatalf("expected fallback conversion to succeed, got %v", err)
	}
	if convRes.ProviderUsed != "good_p" || len(convRes.Trials) != 3 {
		t.Fatalf("expected good_p with 3 trials, got provider=%s trials=%d", convRes.ProviderUsed, len(convRes.Trials))
	}
	if convRes.Trials[0].Outcome != models.TrialOutcomeFailed || convRes.Trials[1].Outcome != models.TrialOutcomeFailed || convRes.Trials[2].Outcome != models.TrialOutcomeSucceeded {
		t.Fatalf("unexpected trial outcomes: %+v", convRes.Trials)
	}

	// All fail -> immutable failed Conversion persisted and returned in ConversionFailedError
	_, _ = ts.conv.UpdatePlatformPreferences(ctx, "admin", []string{"stale_p", "err_p"})
	_, failErr := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
	})
	var cfErr *conversion.ConversionFailedError
	if !errors.As(failErr, &cfErr) || cfErr.Conversion == nil || cfErr.Conversion.Status != models.ConversionStatusFailed {
		t.Fatalf("expected ConversionFailedError with persisted failed conversion, got %v", failErr)
	}

	// Provider performance derived from trials
	perf, err := ts.conv.GetProviderPerformance(ctx, "")
	if err != nil || len(perf) == 0 {
		t.Fatalf("GetProviderPerformance failed: %v", err)
	}
}

func TestConversionComprehensiveEdgeAndNegativePaths(t *testing.T) {
	ts := newConvTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	crB, _, _, _ := ts.cr.CreateCreator(ctx, "Creator B", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "USD", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	btc, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "BTC", Name: "BTC", Category: models.ValueUnitCategoryCrypto, Decimals: 8})
	eth, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "ETH", Name: "ETH", Category: models.ValueUnitCategoryCrypto, Decimals: 18})
	ngn, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "NGN", Name: "NGN", Category: models.ValueUnitCategoryFiat, Decimals: 2})
	_, _ = ts.vu.Deactivate(ctx, "admin", ngn.ID)

	cvInvalid, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "INV", Name: "Inv", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	_, _ = ts.cv.Invalidate(ctx, crA.ID, cvInvalid.ID, "broken")
	cvRetired, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "RET", Name: "Ret", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	_, _ = ts.cv.Retire(ctx, crA.ID, cvRetired.ID)

	cvAct, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "ACT", Name: "Act", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	domNoPrefs, _ := ts.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvAct.ID, Name: "NoPrefs"})

	// Negative amount, invalid/retired custom values, inactive value unit, missing domain context, domain with no prefs
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "-10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for negative source_amount, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: cvInvalid.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for invalid custom value, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: cvRetired.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for retired custom value, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: ngn.ID,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for inactive destination value unit, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
		DomainContextID: "missing-dom",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing domain_context_id, got %v", err)
	}
	if _, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
		DomainContextID: domNoPrefs.ID,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict when domain has no prefs (no silent fallback), got %v", err)
	}

	// Non-owner cannot update or read domain conversion preferences
	if _, err := ts.conv.UpdateDomainPreferences(ctx, crB.ID, domNoPrefs.ID, []string{"p1"}); !errors.Is(err, models.ErrValidation) && !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected error on non-owner UpdateDomainPreferences, got %v", err)
	}

	// Register providers: zero_rate, ok_p1, ok_p2
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "zero_rate", Name: "Zero", Supported: true, MaxRateAgeSeconds: 300})
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "ok_p1", Name: "OK1", Supported: true, MaxRateAgeSeconds: 300})
	_, _ = ts.conv.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{Code: "ok_p2", Name: "OK2", Supported: true, MaxRateAgeSeconds: 300})
	ts.registry.Register("zero_rate", &stubRateProvider{quote: providers.RateQuote{Rate: decimal.Zero, Timestamp: time.Now().UTC()}})
	ts.registry.Register("ok_p1", &stubRateProvider{quote: providers.RateQuote{Rate: decimal.NewFromFloat(0.00001), Timestamp: time.Now().UTC()}})
	ts.registry.Register("ok_p2", &stubRateProvider{quote: providers.RateQuote{Rate: decimal.NewFromInt(15), Timestamp: time.Now().UTC()}})

	// Duplicate provider in list rejected
	if _, err := ts.conv.UpdatePlatformPreferences(ctx, "admin", []string{"ok_p1", "ok_p1"}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for duplicate provider in preferences, got %v", err)
	}

	_, _ = ts.conv.UpdatePlatformPreferences(ctx, "admin", []string{"ok_p1"})
	if _, err := ts.conv.UpdateDomainPreferences(ctx, crB.ID, domNoPrefs.ID, []string{"ok_p1"}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner UpdateDomainPreferences, got %v", err)
	}

	// Fiat -> Crypto using request-level preferences (does not overwrite platform defaults)
	fiatToCrypto, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: usd.ID, SourceAmount: "100",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: btc.ID,
		ProviderPreferences: []string{"zero_rate", "ok_p1"},
	})
	if err != nil || fiatToCrypto.ProviderUsed != "ok_p1" || len(fiatToCrypto.Trials) != 2 {
		t.Fatalf("Fiat->Crypto fallback failed: %v %+v", err, fiatToCrypto)
	}
	platPrefs, _ := ts.conv.GetPlatformPreferences(ctx)
	if len(platPrefs) != 1 || platPrefs[0] != "ok_p1" {
		t.Fatalf("request-level prefs mutated platform defaults: %+v", platPrefs)
	}

	// Crypto -> Crypto
	cryptoToCrypto, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: btc.ID, SourceAmount: "2",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: eth.ID,
		ProviderPreferences: []string{"ok_p2"},
	})
	if err != nil || !cryptoToCrypto.DestinationAmount.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("Crypto->Crypto failed: %v %+v", err, cryptoToCrypto)
	}

	// Withdraw ok_p1 after setting domain prefs ["ok_p1", "ok_p2"]: falls back to ok_p2, historical fiatToCrypto unchanged
	_, _ = ts.conv.UpdateDomainPreferences(ctx, crA.ID, domNoPrefs.ID, []string{"ok_p1", "ok_p2"})
	_, _ = ts.conv.SetProviderSupported(ctx, "admin", "ok_p1", false)

	afterWithdraw, err := ts.conv.Convert(ctx, crA.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindValueUnit, SourceID: btc.ID, SourceAmount: "1",
		DestinationType: models.ConversionValueKindValueUnit, DestinationID: eth.ID,
		DomainContextID: domNoPrefs.ID,
	})
	if err != nil || afterWithdraw.ProviderUsed != "ok_p2" || afterWithdraw.Trials[0].Outcome != models.TrialOutcomeFailed {
		t.Fatalf("expected fallback to ok_p2 after ok_p1 withdrawn, got %v %+v", err, afterWithdraw)
	}

	// Historical conversion remains unchanged
	histConv, err := ts.conv.Get(ctx, crA.ID, fiatToCrypto.ID)
	if err != nil || histConv.ProviderUsed != "ok_p1" {
		t.Fatalf("historical conversion altered: %v %+v", err, histConv)
	}
	// Non-owner cannot read conversion or trials
	if _, err := ts.conv.Get(ctx, crB.ID, fiatToCrypto.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner Conversion.Get, got %v", err)
	}
}
