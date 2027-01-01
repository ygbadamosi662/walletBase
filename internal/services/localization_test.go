package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/creator"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/localization"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage/repositories"
	locrepo "wallet-base/internal/storage/repositories/localization"
)

type memLocStore struct {
	mu           sync.Mutex
	onboards     map[string]models.LocalizationOnboard
	members      map[string]map[string]models.LocalizationOnboardMember // onboardID -> walletID -> member
	integrations map[string]models.LocalizationIntegration
	amendments   map[string]models.LocalizationAmendment
	purchConfigs map[string]models.LocalizationPurchasingConfig
	purchases    map[string]models.LocalizationPurchase
	positions    map[string]models.Position
}

func newMemLocStore(positions map[string]models.Position) *memLocStore {
	return &memLocStore{
		onboards:     make(map[string]models.LocalizationOnboard),
		members:      make(map[string]map[string]models.LocalizationOnboardMember),
		integrations: make(map[string]models.LocalizationIntegration),
		amendments:   make(map[string]models.LocalizationAmendment),
		purchConfigs: make(map[string]models.LocalizationPurchasingConfig),
		purchases:    make(map[string]models.LocalizationPurchase),
		positions:    positions,
	}
}

func (s *memLocStore) Save(_ context.Context, dto locrepo.SaveIntegrationDTO) (*models.LocalizationIntegration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	integ := models.LocalizationIntegration{
		ID: dto.ID, DomainAID: dto.DomainAID, DomainBID: dto.DomainBID, OnboardID: dto.OnboardID,
		AllowAToB: dto.AllowAToB, AllowBToA: dto.AllowBToA, Terms: dto.Terms, Status: dto.Status,
		AcceptedByA: dto.AcceptedByA, AcceptedByB: dto.AcceptedByB, CreatedAt: now, UpdatedAt: now,
	}
	s.integrations[integ.ID] = integ
	return &integ, nil
}
func (s *memLocStore) FindByID(_ context.Context, id string) (*models.LocalizationIntegration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	integ, ok := s.integrations[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := integ
	return &cp, nil
}
func (s *memLocStore) LockIntegrationForUpdate(ctx context.Context, id string) (*models.LocalizationIntegration, error) {
	return s.FindByID(ctx, id)
}
func (s *memLocStore) FindByFilter(_ context.Context, filter locrepo.IntegrationFilter) (*repositories.PaginationDTO[*models.LocalizationIntegration], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*models.LocalizationIntegration
	for _, integ := range s.integrations {
		if filter.DomainID != "" && integ.DomainAID != filter.DomainID && integ.DomainBID != filter.DomainID {
			continue
		}
		if filter.Status != nil && integ.Status != *filter.Status {
			continue
		}
		cp := integ
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.LocalizationIntegration]{
		Items: out, Meta: repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}
func (s *memLocStore) Update(context.Context, locrepo.SaveIntegrationDTO) error { return nil }
func (s *memLocStore) Delete(context.Context, string) error                     { return nil }
func (s *memLocStore) UpdateIntegration(_ context.Context, integ *models.LocalizationIntegration) (*models.LocalizationIntegration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *integ
	cp.UpdatedAt = time.Now().UTC()
	s.integrations[cp.ID] = cp
	return &cp, nil
}
func (s *memLocStore) SaveAmendment(_ context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *am
	cp.CreatedAt = time.Now().UTC()
	cp.UpdatedAt = cp.CreatedAt
	s.amendments[cp.ID] = cp
	return &cp, nil
}
func (s *memLocStore) FindAmendmentByID(_ context.Context, id string) (*models.LocalizationAmendment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	am, ok := s.amendments[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := am
	return &cp, nil
}
func (s *memLocStore) UpdateAmendment(_ context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *am
	cp.UpdatedAt = time.Now().UTC()
	s.amendments[cp.ID] = cp
	return &cp, nil
}
func (s *memLocStore) SaveOnboard(_ context.Context, ob *models.LocalizationOnboard) (*models.LocalizationOnboard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *ob
	cp.CreatedAt = time.Now().UTC()
	cp.UpdatedAt = cp.CreatedAt
	s.onboards[cp.ID] = cp
	return &cp, nil
}
func (s *memLocStore) FindOnboardByID(_ context.Context, id string) (*models.LocalizationOnboard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ob, ok := s.onboards[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := ob
	return &cp, nil
}
func (s *memLocStore) ListOnboardsByDomain(_ context.Context, domainID string, _, _ int) (*repositories.PaginationDTO[*models.LocalizationOnboard], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*models.LocalizationOnboard
	for _, ob := range s.onboards {
		if ob.DomainID == domainID {
			cp := ob
			out = append(out, &cp)
		}
	}
	return &repositories.PaginationDTO[*models.LocalizationOnboard]{
		Items: out, Meta: repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}
func (s *memLocStore) AddOnboardMember(_ context.Context, m *models.LocalizationOnboardMember) (*models.LocalizationOnboardMember, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[m.OnboardID] == nil {
		s.members[m.OnboardID] = make(map[string]models.LocalizationOnboardMember)
	}
	cp := *m
	cp.AddedAt = time.Now().UTC()
	s.members[m.OnboardID][m.WalletID] = cp
	return &cp, nil
}
func (s *memLocStore) RemoveOnboardMember(_ context.Context, onboardID, walletID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[onboardID] == nil {
		return models.ErrNotFound
	}
	if _, ok := s.members[onboardID][walletID]; !ok {
		return models.ErrNotFound
	}
	delete(s.members[onboardID], walletID)
	return nil
}
func (s *memLocStore) IsWalletMemberOfOnboard(_ context.Context, onboardID, walletID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.members[onboardID][walletID]
	return ok, nil
}
func (s *memLocStore) IsHolderMemberOfOnboard(_ context.Context, onboardID, holderID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.members[onboardID] {
		if m.HolderID == holderID {
			return true, nil
		}
	}
	return false, nil
}
func (s *memLocStore) ListOnboardMembers(_ context.Context, onboardID, holderID string, _, _ int) (*repositories.PaginationDTO[*models.LocalizationOnboardMember], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*models.LocalizationOnboardMember
	for _, m := range s.members[onboardID] {
		if holderID != "" && m.HolderID != holderID {
			continue
		}
		cp := m
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.LocalizationOnboardMember]{
		Items: out, Meta: repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}
func (s *memLocStore) UpsertPurchasingConfig(_ context.Context, cfg *models.LocalizationPurchasingConfig) (*models.LocalizationPurchasingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := cfg.IntegrationID + ":" + cfg.PurchasingDomainID + ":" + cfg.SellingDomainID
	cp := *cfg
	cp.CreatedAt = time.Now().UTC()
	cp.UpdatedAt = cp.CreatedAt
	s.purchConfigs[key] = cp
	return &cp, nil
}
func (s *memLocStore) FindPurchasingConfig(_ context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationPurchasingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := integrationID + ":" + purchasingDomainID + ":" + sellingDomainID
	cfg, ok := s.purchConfigs[key]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := cfg
	return &cp, nil
}
func (s *memLocStore) SavePurchase(_ context.Context, p *models.LocalizationPurchase) (*models.LocalizationPurchase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *p
	cp.CreatedAt = time.Now().UTC()
	s.purchases[cp.ID] = cp
	return &cp, nil
}
func (s *memLocStore) GetOutstandingPostpaidAmount(_ context.Context, integrationID, purchasingDomainID, sellingDomainID string) (decimal.Decimal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := decimal.Zero
	for _, lp := range s.purchases {
		if lp.IntegrationID == integrationID && lp.PurchasingDomainID == purchasingDomainID && lp.SellingDomainID == sellingDomainID && lp.Arrangement == models.PurchasingArrangementPostpaid {
			if pos, ok := s.positions[lp.PositionID]; ok && !pos.Settled {
				sum = sum.Add(lp.Quantity)
			}
		}
	}
	return sum, nil
}
func (s *memLocStore) HasUnsettledPostpaidPurchases(_ context.Context, integrationID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, lp := range s.purchases {
		if lp.IntegrationID == integrationID && lp.Arrangement == models.PurchasingArrangementPostpaid {
			if pos, ok := s.positions[lp.PositionID]; ok && !pos.Settled {
				return true, nil
			}
		}
	}
	return false, nil
}

type locTestSuite struct {
	m   *acctMem
	cr  *creator.Service
	vu  *value_unit.Service
	cv  *custom_value.Service
	dom *domain.Service
	wal *wallet.Service
	pos *position.Service
	use *usage.Service
	loc *localization.Service
}

func newLocTestSuite() *locTestSuite {
	m := newAcctMem()
	auditSvc := audit.NewService(&memAuditStore{m.memStore})
	vuSt := &memVUStore{m.memStore}
	cvSt := &memCVStore{m.memStore}
	domSt := &memDomStore{m.memStore}
	walSt := &memAcctWalletStore{acctMem: m, memWalletStore: memWalletStore{m.memStore}}
	posSt := &memPosStore{m}
	useSt := &memUseStore{m}
	locSt := newMemLocStore(m.positions)

	walSvc := wallet.NewService(walSt, domSt, m, auditSvc)
	walSvc.SetAccountingStores(posSt, useSt)

	return &locTestSuite{
		m:   m,
		cr:  creator.NewService(&memCreatorStore{m.memStore}, &memCredStore{m.memStore}, m, auditSvc),
		vu:  value_unit.NewService(vuSt, m, auditSvc),
		cv:  custom_value.NewService(cvSt, vuSt, domSt, walSt, m, auditSvc),
		dom: domain.NewService(domSt, cvSt, walSt, m, auditSvc),
		wal: walSvc,
		pos: position.NewService(posSt, domSt, cvSt, walSt, m, auditSvc),
		use: usage.NewService(useSt, domSt, cvSt, walSt, m, auditSvc),
		loc: localization.NewService(locSt, domSt, cvSt, walSt, posSt, m, auditSvc),
	}
}

func TestLocalizationLifecycleOnboardPurchasingAndTermination(t *testing.T) {
	ts := newLocTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	crB, _, _, _ := ts.cr.CreateCreator(ctx, "Creator B", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "USD", Category: models.ValueUnitCategoryFiat, Decimals: 2})

	cvA, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "ACred", Name: "A Cred", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := ts.cv.Create(ctx, crB.ID, custom_value.CreateInput{Code: "BCred", Name: "B Cred", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	domA, _ := ts.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Domain A"})
	domB, _ := ts.dom.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Domain B"})

	// Create individual wallet in B and onboard in B
	wBInd, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-b1"})
	obB, err := ts.loc.CreateOnboard(ctx, crB.ID, domB.ID, "B Eligible", "")
	if err != nil {
		t.Fatalf("CreateOnboard: %v", err)
	}
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID}); err != nil {
		t.Fatalf("AddOnboardMembers: %v", err)
	}

	// BulkAddOnboardMembersByFilter onboards all active individual wallets in domB (excluding inactive/domain wallets)
	wBInd2, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-b2"})
	wBInactive, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-b3"})
	_, _ = ts.wal.Deactivate(ctx, crB.ID, wBInactive.ID)
	obFiltered, err := ts.loc.CreateOnboard(ctx, crB.ID, domB.ID, "B Filtered", "")
	if err != nil {
		t.Fatalf("CreateOnboard filtered: %v", err)
	}
	filteredAdded, err := ts.loc.BulkAddOnboardMembersByFilter(ctx, crB.ID, obFiltered.ID, localization.OnboardWalletFilter{})
	if err != nil || len(filteredAdded) != 2 {
		t.Fatalf("expected 2 active individual wallets onboarded by filter, got %v len=%d", err, len(filteredAdded))
	}

	// Expressive balance-range + created_at filter
	_, _ = ts.pos.Create(ctx, crB.ID, position.CreateInput{DomainID: domB.ID, WalletID: wBInd2.ID, Quantity: "50"})
	minBal := decimal.NewFromInt(25)
	maxBal := decimal.NewFromInt(100)
	after := time.Now().UTC().Add(-1 * time.Hour)
	before := time.Now().UTC().Add(1 * time.Hour)
	obRange, _ := ts.loc.CreateOnboard(ctx, crB.ID, domB.ID, "B Balance Range", "")
	rangeAdded, err := ts.loc.BulkAddOnboardMembersByFilter(ctx, crB.ID, obRange.ID, localization.OnboardWalletFilter{
		MinBalance:    &minBal,
		MaxBalance:    &maxBal,
		CreatedAfter:  &after,
		CreatedBefore: &before,
	})
	if err != nil || len(rangeAdded) != 1 || rangeAdded[0].WalletID != wBInd2.ID {
		t.Fatalf("expected only wBInd2 in balance range [25,100], got %v %+v", err, rangeAdded)
	}

	// Propose A -> B integration with postpaid min=20, max=50
	terms := models.IntegrationTerms{
		AToB: models.DirectionTerms{
			AllowPrepaid:           true,
			AllowPostpaid:          true,
			MinPostpaidPurchase:    decimal.NewFromInt(20),
			MaxOutstandingPostpaid: decimal.NewFromInt(50),
		},
	}
	integ, err := ts.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID,
		OnboardID: obB.ID, AllowAToB: true, AllowBToA: false, Terms: terms,
	})
	if err != nil || integ.Status != models.LocalizationStatusPendingAcceptance {
		t.Fatalf("ProposeIntegration failed: %v %+v", err, integ)
	}

	// Cannot purchase before bilateral acceptance
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "25",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict purchasing before acceptance, got %v", err)
	}

	// B accepts -> becomes effective
	integ, err = ts.loc.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID)
	if err != nil || integ.Status != models.LocalizationStatusEffective {
		t.Fatalf("AcceptIntegration failed: %v %+v", err, integ)
	}

	// Integrated wallet established once, no duplicates
	iw1, err := ts.loc.EstablishOrGetIntegratedWallet(ctx, crB.ID, integ.ID, domB.ID, domA.ID)
	if err != nil {
		t.Fatalf("EstablishOrGetIntegratedWallet: %v", err)
	}
	iw2, err := ts.loc.EstablishOrGetIntegratedWallet(ctx, crB.ID, integ.ID, domB.ID, domA.ID)
	if err != nil || iw1.ID != iw2.ID {
		t.Fatalf("expected same integrated wallet without duplicate, got %v %v", iw1.ID, iw2.ID)
	}

	// Postpaid below minimum (10 < 20) rejected
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "10",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict below min postpaid, got %v", err)
	}

	// Valid postpaid purchase of 35 -> remaining capacity = 15, Position.Settled == false
	lp1, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "35",
	})
	if err != nil {
		t.Fatalf("PurchasePosition 35: %v", err)
	}
	if pos1, err := ts.pos.Get(ctx, crA.ID, lp1.PositionID); err != nil || pos1.Settled {
		t.Fatalf("expected postpaid position settled=false, got %v %+v", err, pos1)
	}

	// Prepaid purchase is not supported in Localization PurchasePosition (postpaid only)
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPrepaid, Quantity: "10",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for prepaid PurchasePosition, got %v", err)
	}

	// Purchase of 20 would exceed max 50 (35+20=55) -> entire purchase rejected (no silent reduction to 15)
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "20",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict exceeding max postpaid, got %v", err)
	}

	// Suspension blocks purchase; reactivation restores it
	if _, err := ts.loc.Suspend(ctx, crA.ID, integ.ID, domA.ID); err != nil {
		t.Fatalf("Suspend: %v", err)
	}
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "20",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict purchasing while suspended, got %v", err)
	}
	if _, err := ts.loc.Reactivate(ctx, crA.ID, integ.ID, domA.ID); err != nil {
		t.Fatalf("Reactivate: %v", err)
	}

	// Termination blocked while postpaid position lp1.PositionID is unsettled
	if _, err := ts.loc.ProposeTermination(ctx, crA.ID, integ.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict proposing termination with unsettled postpaid position, got %v", err)
	}

	// Settle the postpaid position -> termination can proceed bilaterally
	if _, err := ts.pos.Settle(ctx, crA.ID, lp1.PositionID); err != nil {
		t.Fatalf("Settle lp1 position: %v", err)
	}
	if _, err := ts.loc.ProposeTermination(ctx, crA.ID, integ.ID, domA.ID); err != nil {
		t.Fatalf("ProposeTermination: %v", err)
	}
	integ, err = ts.loc.AcceptTermination(ctx, crB.ID, integ.ID, domB.ID)
	if err != nil || integ.Status != models.LocalizationStatusTerminatedSettling {
		t.Fatalf("AcceptTermination failed: %v %+v", err, integ)
	}

	// Onboard remains manageable during terminated_settling; purchasing config is frozen
	if err := ts.loc.RemoveOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID}); err != nil {
		t.Fatalf("expected onboard management allowed during terminated_settling: %v", err)
	}
	if _, err := ts.loc.UpsertPurchasingConfig(ctx, crB.ID, integ.ID, domB.ID, domA.ID, true, "20"); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict updating purchasing config during terminated_settling, got %v", err)
	}

	// Complete blocked while integrated wallet balance is 35 (non-zero)
	if _, err := ts.loc.Complete(ctx, crA.ID, integ.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict completing with non-zero integrated wallet balance, got %v", err)
	}

	// Consume the 35 from integrated wallet -> Complete succeeds
	if _, err := ts.use.Create(ctx, crA.ID, usage.CreateInput{
		DomainID: domA.ID, WalletID: iw1.ID, Quantity: "35",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "settle-out"},
	}); err != nil {
		t.Fatalf("Usage from integrated wallet: %v", err)
	}
	integ, err = ts.loc.Complete(ctx, crA.ID, integ.ID, domA.ID)
	if err != nil || integ.Status != models.LocalizationStatusCompleted {
		t.Fatalf("Complete failed: %v %+v", err, integ)
	}
}

func TestLocalizationComprehensiveEdgeAndNegativePaths(t *testing.T) {
	ts := newLocTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	crB, _, _, _ := ts.cr.CreateCreator(ctx, "Creator B", "k")
	crC, _, _, _ := ts.cr.CreateCreator(ctx, "Creator C", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "USD", Category: models.ValueUnitCategoryFiat, Decimals: 2})

	cvA, _ := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "A", Name: "A", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := ts.cv.Create(ctx, crB.ID, custom_value.CreateInput{Code: "B", Name: "B", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvC, _ := ts.cv.Create(ctx, crC.ID, custom_value.CreateInput{Code: "C", Name: "C", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	domA, _ := ts.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Dom A"})
	domB, _ := ts.dom.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Dom B"})
	domC, _ := ts.dom.Create(ctx, crC.ID, domain.CreateInput{CustomValueID: cvC.ID, Name: "Dom C"})

	wBInd, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "u-b"})
	wBDom, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeDomain, OwnerID: domB.ID})
	wBClosed, _ := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "u-b-closed"})
	_, _ = ts.wal.Close(ctx, crB.ID, wBClosed.ID)

	obB, _ := ts.loc.CreateOnboard(ctx, crB.ID, domB.ID, "Onboard B", "")
	obB2, _ := ts.loc.CreateOnboard(ctx, crB.ID, domB.ID, "Onboard B2", "")

	// Onboard validation: reject domain-owned wallet, closed wallet, wrong-domain wallet, invalid filter ranges
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBDom.ID}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation adding domain-owned wallet to onboard, got %v", err)
	}
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBClosed.ID}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict adding closed wallet to onboard, got %v", err)
	}
	wAInd, _ := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "u-a"})
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wAInd.ID}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict adding foreign domain wallet to onboard, got %v", err)
	}
	minB, maxB := decimal.NewFromInt(100), decimal.NewFromInt(10)
	if _, err := ts.loc.BulkAddOnboardMembersByFilter(ctx, crB.ID, obB.ID, localization.OnboardWalletFilter{MinBalance: &minB, MaxBalance: &maxB}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for min_balance > max_balance, got %v", err)
	}

	// Same holder in multiple onboards simultaneously
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID}); err != nil {
		t.Fatalf("AddOnboardMembers obB: %v", err)
	}
	if _, err := ts.loc.AddOnboardMembers(ctx, crB.ID, obB2.ID, []string{wBInd.ID}); err != nil {
		t.Fatalf("AddOnboardMembers obB2: %v", err)
	}

	// Integration creation rejections: self-integration, no direction, non-participant onboard
	if _, err := ts.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domA.ID, OnboardID: obB.ID, AllowAToB: true,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for self-integration, got %v", err)
	}
	if _, err := ts.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, OnboardID: obB.ID, AllowAToB: false, AllowBToA: false,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for no direction enabled, got %v", err)
	}
	if _, err := ts.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domC.ID, OnboardID: obB.ID, AllowAToB: true,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for non-participant onboard, got %v", err)
	}

	// Multiple simultaneous integrations reusing the same onboard (A<->B and C<->B)
	terms := models.IntegrationTerms{
		AToB: models.DirectionTerms{AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(10), MaxOutstandingPostpaid: decimal.NewFromInt(100)},
		BToA: models.DirectionTerms{AllowPostpaid: false},
	}
	integAB, err := ts.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID, OnboardID: obB.ID,
		AllowAToB: true, AllowBToA: true, Terms: terms,
	})
	if err != nil {
		t.Fatalf("ProposeIntegration AB: %v", err)
	}
	integCB, err := ts.loc.ProposeIntegration(ctx, crC.ID, localization.ProposeIntegrationInput{
		DomainAID: domC.ID, DomainBID: domB.ID, ProposingDomainID: domC.ID, OnboardID: obB.ID,
		AllowAToB: true, Terms: terms,
	})
	if err != nil {
		t.Fatalf("ProposeIntegration CB reusing obB: %v", err)
	}
	_, _ = ts.loc.AcceptIntegration(ctx, crB.ID, integAB.ID, domB.ID)
	_, _ = ts.loc.AcceptIntegration(ctx, crB.ID, integCB.ID, domB.ID)

	// Non-participant cannot access integration
	if _, err := ts.loc.GetIntegration(ctx, crC.ID, integAB.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-participant GetIntegration, got %v", err)
	}

	// Commercial amendments: rejected amendment preserves original terms; accepted by both updates terms
	am1, err := ts.loc.ProposeAmendment(ctx, crA.ID, integAB.ID, domA.ID, models.IntegrationTerms{
		AToB: models.DirectionTerms{AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(50), MaxOutstandingPostpaid: decimal.NewFromInt(500)},
	})
	if err != nil {
		t.Fatalf("ProposeAmendment: %v", err)
	}
	if _, err := ts.loc.RejectAmendment(ctx, crB.ID, am1.ID, domB.ID); err != nil {
		t.Fatalf("RejectAmendment: %v", err)
	}
	if _, err := ts.loc.AcceptAmendment(ctx, crB.ID, am1.ID, domB.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict accepting rejected amendment, got %v", err)
	}
	am2, _ := ts.loc.ProposeAmendment(ctx, crA.ID, integAB.ID, domA.ID, models.IntegrationTerms{
		AToB: models.DirectionTerms{AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(5), MaxOutstandingPostpaid: decimal.NewFromInt(200)},
	})
	am2Done, err := ts.loc.AcceptAmendment(ctx, crB.ID, am2.ID, domB.ID)
	if err != nil || am2Done.Status != models.AmendmentStatusAccepted {
		t.Fatalf("AcceptAmendment failed: %v %+v", err, am2Done)
	}

	// Direction closing blocks future purchases; reopening restores
	if _, err := ts.loc.ChangeDirections(ctx, crA.ID, integAB.ID, domA.ID, false, true); err != nil {
		t.Fatalf("ChangeDirections close A->B: %v", err)
	}
	if _, err := ts.loc.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integAB.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID, Quantity: "20",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict purchasing in closed direction, got %v", err)
	}
	_, _ = ts.loc.ChangeDirections(ctx, crA.ID, integAB.ID, domA.ID, true, true)

	// PurchasingConfig validation: B->A does not allow postpaid; A->B rejects out-of-bounds replenish_amount
	if _, err := ts.loc.UpsertPurchasingConfig(ctx, crA.ID, integAB.ID, domA.ID, domB.ID, true, "10"); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict enabling auto postpaid when seller disallows postpaid, got %v", err)
	}
	if _, err := ts.loc.UpsertPurchasingConfig(ctx, crB.ID, integAB.ID, domB.ID, domA.ID, true, "999"); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for replenish_amount > max, got %v", err)
	}
	if _, err := ts.loc.UpsertPurchasingConfig(ctx, crA.ID, integAB.ID, domB.ID, domA.ID, true, "10"); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-purchasing-domain updating purchasing config, got %v", err)
	}

	// Unilateral termination cannot move to terminated_settling; ReplaceOnboard works during terminated_settling and fails after Complete
	if _, err := ts.loc.AcceptTermination(ctx, crA.ID, integAB.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on unilateral AcceptTermination, got %v", err)
	}
	_, _ = ts.loc.ProposeTermination(ctx, crA.ID, integAB.ID, domA.ID)
	_, _ = ts.loc.AcceptTermination(ctx, crB.ID, integAB.ID, domB.ID)
	if _, err := ts.loc.Suspend(ctx, crA.ID, integAB.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict suspending terminated_settling integration, got %v", err)
	}
	if _, err := ts.loc.ReplaceIntegrationOnboard(ctx, crB.ID, integAB.ID, domB.ID, obB2.ID); err != nil {
		t.Fatalf("expected ReplaceIntegrationOnboard allowed during terminated_settling, got %v", err)
	}
	_, _ = ts.loc.Complete(ctx, crA.ID, integAB.ID, domA.ID)
	if _, err := ts.loc.ReplaceIntegrationOnboard(ctx, crB.ID, integAB.ID, domB.ID, obB.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict replacing onboard after completion, got %v", err)
	}
}
