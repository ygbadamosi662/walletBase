package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/providers"
	"wallet-base/internal/services"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/barter_exchange"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/creator"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/localization"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage/repositories"
	barterrepo "wallet-base/internal/storage/repositories/barter_exchange"
)

type memBarterStore struct {
	mu           sync.Mutex
	defaults     models.BarterPlatformDefaults
	wbConfigs    map[string]models.BarterWalletBalancingConfig
	ppConfigs    map[string]models.BarterPositionPurchasingConfig
	autoConfigs  map[string]models.BarterAutoCallInConfig
	exchanges    map[string]models.BarterExchange
	locks        map[string]models.WalletBalanceLock
	reservations map[string][]models.BarterReservation
	obligations  map[string][]models.BarterObligation
	attempts     map[string][]models.BarterCallInAttempt
	listDueErr   error
}

func newMemBarterStore() *memBarterStore {
	return &memBarterStore{
		defaults: models.BarterPlatformDefaults{
			ID: "default", PreparationTimeoutSeconds: 60, DefaultTTLSeconds: 300,
			MinTTLSeconds: 30, MaxTTLSeconds: 86400, DefaultRetryIntervalsSec: []int64{5, 15, 30}, DefaultMaxRetries: 3,
		},
		wbConfigs:    make(map[string]models.BarterWalletBalancingConfig),
		ppConfigs:    make(map[string]models.BarterPositionPurchasingConfig),
		autoConfigs:  make(map[string]models.BarterAutoCallInConfig),
		exchanges:    make(map[string]models.BarterExchange),
		locks:        make(map[string]models.WalletBalanceLock),
		reservations: make(map[string][]models.BarterReservation),
		obligations:  make(map[string][]models.BarterObligation),
		attempts:     make(map[string][]models.BarterCallInAttempt),
	}
}

func (s *memBarterStore) Save(_ context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *ex
	cp.CreatedAt = time.Now().UTC()
	cp.UpdatedAt = cp.CreatedAt
	s.exchanges[cp.ID] = cp
	return &cp, nil
}
func (s *memBarterStore) FindByID(_ context.Context, id string) (*models.BarterExchange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ex, ok := s.exchanges[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := ex
	return &cp, nil
}
func (s *memBarterStore) LockForUpdate(ctx context.Context, id string) (*models.BarterExchange, error) {
	return s.FindByID(ctx, id)
}
func (s *memBarterStore) FindByFilter(_ context.Context, filter barterrepo.ExchangeFilter) (*repositories.PaginationDTO[*models.BarterExchange], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	var out []*models.BarterExchange
	for _, ex := range s.exchanges {
		if filter.Status != nil && ex.Status != *filter.Status {
			continue
		}
		if filter.PurchasingDomainID != "" && ex.PurchasingDomainID != filter.PurchasingDomainID {
			continue
		}
		if filter.RequestingDomainID != "" && ex.RequestingDomainID != filter.RequestingDomainID {
			continue
		}
		if filter.DomainID != "" && ex.RequestingDomainID != filter.DomainID && ex.PurchasingDomainID != filter.DomainID {
			continue
		}
		if filter.DueCallInOnly {
			if ex.Status != models.BarterStatusReadyForCallIn || !ex.AutoCallInEnabled || ex.NextRetryAt == nil || ex.NextRetryAt.After(now) {
				continue
			}
			if ex.ExpiresAt != nil && !now.Before(*ex.ExpiresAt) {
				continue
			}
		}
		cp := ex
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.BarterExchange]{
		Items: out, Meta: repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}
func (s *memBarterStore) ListDueAutoCallIns(_ context.Context, now time.Time, limit int) ([]*models.BarterExchange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listDueErr != nil {
		return nil, s.listDueErr
	}
	var out []*models.BarterExchange
	for _, ex := range s.exchanges {
		if ex.Status == models.BarterStatusReadyForCallIn && ex.AutoCallInEnabled && ex.NextRetryAt != nil && !ex.NextRetryAt.After(now) {
			cp := ex
			out = append(out, &cp)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}
func (s *memBarterStore) Update(ctx context.Context, ex *models.BarterExchange) error {
	_, err := s.UpdateExchange(ctx, ex)
	return err
}
func (s *memBarterStore) Delete(context.Context, string) error { return nil }
func (s *memBarterStore) UpdateExchange(_ context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *ex
	cp.UpdatedAt = time.Now().UTC()
	s.exchanges[cp.ID] = cp
	return &cp, nil
}
func (s *memBarterStore) SaveLock(_ context.Context, lock *models.WalletBalanceLock) (*models.WalletBalanceLock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *lock
	cp.CreatedAt = time.Now().UTC()
	s.locks[cp.BarterExchangeID] = cp
	return &cp, nil
}
func (s *memBarterStore) FindLockByExchangeID(_ context.Context, exchangeID string) (*models.WalletBalanceLock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.locks[exchangeID]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := l
	return &cp, nil
}
func (s *memBarterStore) UpdateLockStatus(_ context.Context, lockID string, status models.BalanceLockStatus) (*models.WalletBalanceLock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for exID, l := range s.locks {
		if l.ID == lockID {
			l.Status = status
			if status != models.BalanceLockActive {
				now := time.Now().UTC()
				l.ReleasedAt = &now
			}
			s.locks[exID] = l
			cp := l
			return &cp, nil
		}
	}
	return nil, models.ErrNotFound
}
func (s *memBarterStore) SaveReservation(_ context.Context, res *models.BarterReservation) (*models.BarterReservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *res
	cp.CreatedAt = time.Now().UTC()
	s.reservations[cp.BarterExchangeID] = append(s.reservations[cp.BarterExchangeID], cp)
	return &cp, nil
}
func (s *memBarterStore) ListReservationsByExchange(_ context.Context, exchangeID string) ([]models.BarterReservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.BarterReservation(nil), s.reservations[exchangeID]...), nil
}
func (s *memBarterStore) SaveObligation(_ context.Context, ob *models.BarterObligation) (*models.BarterObligation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *ob
	cp.CreatedAt = time.Now().UTC()
	s.obligations[cp.BarterExchangeID] = append(s.obligations[cp.BarterExchangeID], cp)
	return &cp, nil
}
func (s *memBarterStore) ListObligationsByExchange(_ context.Context, exchangeID string) ([]models.BarterObligation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.BarterObligation(nil), s.obligations[exchangeID]...), nil
}
func (s *memBarterStore) UpdateObligationOutcome(_ context.Context, id string, status models.ObligationOutcomeStatus, reason string, posID *string) (*models.BarterObligation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for exID, list := range s.obligations {
		for i := range list {
			if list[i].ID == id {
				now := time.Now().UTC()
				list[i].OutcomeStatus = status
				list[i].FailureReason = reason
				list[i].ResultingPositionID = posID
				list[i].ExecutedAt = &now
				s.obligations[exID] = list
				cp := list[i]
				return &cp, nil
			}
		}
	}
	return nil, models.ErrNotFound
}
func (s *memBarterStore) SaveCallInAttempt(_ context.Context, att *models.BarterCallInAttempt) (*models.BarterCallInAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *att
	cp.AttemptTimestamp = time.Now().UTC()
	s.attempts[cp.BarterExchangeID] = append(s.attempts[cp.BarterExchangeID], cp)
	return &cp, nil
}
func (s *memBarterStore) ListCallInAttempts(_ context.Context, exchangeID string) ([]models.BarterCallInAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.BarterCallInAttempt(nil), s.attempts[exchangeID]...), nil
}
func (s *memBarterStore) GetPlatformDefaults(context.Context) (*models.BarterPlatformDefaults, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := s.defaults
	return &cp, nil
}
func (s *memBarterStore) UpdatePlatformDefaults(_ context.Context, def *models.BarterPlatformDefaults) (*models.BarterPlatformDefaults, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defaults = *def
	cp := s.defaults
	return &cp, nil
}
func (s *memBarterStore) UpsertWalletBalancingConfig(_ context.Context, cfg *models.BarterWalletBalancingConfig) (*models.BarterWalletBalancingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *cfg
	s.wbConfigs[cfg.IntegrationID+":"+cfg.DomainID] = cp
	return &cp, nil
}
func (s *memBarterStore) FindWalletBalancingConfig(_ context.Context, integID, domID string) (*models.BarterWalletBalancingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.wbConfigs[integID+":"+domID]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := c
	return &cp, nil
}
func (s *memBarterStore) UpsertPositionPurchasingConfig(_ context.Context, cfg *models.BarterPositionPurchasingConfig) (*models.BarterPositionPurchasingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *cfg
	s.ppConfigs[cfg.IntegrationID+":"+cfg.PurchasingDomainID+":"+cfg.SellingDomainID] = cp
	return &cp, nil
}
func (s *memBarterStore) FindPositionPurchasingConfig(_ context.Context, integID, purDomID, sellDomID string) (*models.BarterPositionPurchasingConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.ppConfigs[integID+":"+purDomID+":"+sellDomID]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := c
	return &cp, nil
}
func (s *memBarterStore) UpsertAutoCallInConfig(_ context.Context, cfg *models.BarterAutoCallInConfig) (*models.BarterAutoCallInConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *cfg
	s.autoConfigs[cfg.IntegrationID+":"+cfg.DomainID] = cp
	return &cp, nil
}
func (s *memBarterStore) FindAutoCallInConfig(_ context.Context, integID, domID string) (*models.BarterAutoCallInConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.autoConfigs[integID+":"+domID]
	if !ok {
		return nil, models.ErrNotFound
	}
	cp := c
	return &cp, nil
}

// Lock-aware wallet store + rollback-capable TxManager for unit testing BarterExchange atomicity.
type memBarterWalletStore struct {
	*memAcctWalletStore
	barterSt *memBarterStore
}

func (w *memBarterWalletStore) GetWalletBalance(ctx context.Context, walletID string) (decimal.Decimal, error) {
	base, err := w.memAcctWalletStore.GetWalletBalance(ctx, walletID)
	if err != nil {
		return decimal.Zero, err
	}
	w.barterSt.mu.Lock()
	defer w.barterSt.mu.Unlock()
	for _, l := range w.barterSt.locks {
		if l.WalletID == walletID && l.Status == models.BalanceLockActive {
			base = base.Sub(l.Amount)
		}
	}
	return base, nil
}

type rollbackMemTx struct {
	m        *acctMem
	barterSt *memBarterStore
}

func (r *rollbackMemTx) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	r.m.txMu.Lock()
	defer r.m.txMu.Unlock()

	// Snapshot usages & locks so failed call-in rolls back cleanly in unit tests
	r.m.mu.Lock()
	useSnap := make(map[string]models.Usage, len(r.m.usages))
	for k, v := range r.m.usages {
		useSnap[k] = v
	}
	r.m.mu.Unlock()

	r.barterSt.mu.Lock()
	lockSnap := make(map[string]models.WalletBalanceLock, len(r.barterSt.locks))
	for k, v := range r.barterSt.locks {
		lockSnap[k] = v
	}
	r.barterSt.mu.Unlock()

	err := fn(ctx)
	if err != nil {
		r.m.mu.Lock()
		r.m.usages = useSnap
		r.m.mu.Unlock()
		r.barterSt.mu.Lock()
		r.barterSt.locks = lockSnap
		r.barterSt.mu.Unlock()
	}
	return err
}

type barterSuite struct {
	m        *acctMem
	barterSt *memBarterStore
	cr       *creator.Service
	vu       *value_unit.Service
	cv       *custom_value.Service
	dom      *domain.Service
	wal      *wallet.Service
	pos      *position.Service
	use      *usage.Service
	conv     *conversion.Service
	loc      *localization.Service
	barter   *barter_exchange.Service
}

func newBarterSuite() *barterSuite {
	m := newAcctMem()
	barterSt := newMemBarterStore()
	tx := &rollbackMemTx{m: m, barterSt: barterSt}
	auditSvc := audit.NewService(&memAuditStore{m.memStore})
	vuSt := &memVUStore{m.memStore}
	cvSt := &memCVStore{m.memStore}
	domSt := &memDomStore{m.memStore}
	walSt := &memBarterWalletStore{
		memAcctWalletStore: &memAcctWalletStore{acctMem: m, memWalletStore: memWalletStore{m.memStore}},
		barterSt:           barterSt,
	}
	posSt := &memPosStore{m}
	useSt := &memUseStore{m}
	convSt := newMemConvStore()
	locSt := newMemLocStore(m.positions)
	reg := providers.NewProviderRegistry()

	walSvc := wallet.NewService(walSt, domSt, tx, auditSvc)
	walSvc.SetAccountingStores(posSt, useSt)
	convSvc := conversion.NewService(convSt, vuSt, cvSt, domSt, reg, tx, auditSvc)
	locSvc := localization.NewService(locSt, domSt, cvSt, walSt, posSt, tx, auditSvc)

	return &barterSuite{
		m: m, barterSt: barterSt,
		cr:     creator.NewService(&memCreatorStore{m.memStore}, &memCredStore{m.memStore}, tx, auditSvc),
		vu:     value_unit.NewService(vuSt, tx, auditSvc),
		cv:     custom_value.NewService(cvSt, vuSt, domSt, walSt, tx, auditSvc),
		dom:    domain.NewService(domSt, cvSt, walSt, tx, auditSvc),
		wal:    walSvc,
		pos:    position.NewService(posSt, domSt, cvSt, walSt, tx, auditSvc),
		use:    usage.NewService(useSt, domSt, cvSt, walSt, tx, auditSvc),
		conv:   convSvc,
		loc:    locSvc,
		barter: barter_exchange.NewService(barterSt, locSt, domSt, cvSt, walSt, useSt, convSvc, locSvc, tx, auditSvc),
	}
}

func setupBarterFixture(t *testing.T) (*barterSuite, string, string, string, string, string, string) {
	t.Helper()
	ctx := context.Background()
	s := newBarterSuite()

	crA, _, _, _ := s.cr.CreateCreator(ctx, "Creator A", "k")
	crB, _, _, _ := s.cr.CreateCreator(ctx, "Creator B", "k")
	usd, _ := s.vu.Create(ctx, "admin", value_unit.CreateInput{Code: "USD", Name: "USD", Category: models.ValueUnitCategoryFiat, Decimals: 2})

	// A-Credit = 1 USD, B-Credit = 2 USD => 2 A-Credit = 1 B-Credit
	cvA, _ := s.cv.Create(ctx, crA.ID, custom_value.CreateInput{Code: "A-Credit", Name: "A", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := s.cv.Create(ctx, crB.ID, custom_value.CreateInput{Code: "B-Credit", Name: "B", BackingValueUnitID: usd.ID, BackingAmount: "2"})
	domA, _ := s.dom.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Domain A"})
	domB, _ := s.dom.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Domain B"})

	wBInd, _ := s.wal.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "holder-b1"})
	_, _ = s.pos.Create(ctx, crB.ID, position.CreateInput{DomainID: domB.ID, WalletID: wBInd.ID, Quantity: "5"})

	obB, _ := s.loc.CreateOnboard(ctx, crB.ID, domB.ID, "Onboard B", "")
	_, _ = s.loc.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID})

	integ, _ := s.loc.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID, OnboardID: obB.ID, AllowAToB: true,
		Terms: models.IntegrationTerms{
			AToB: models.DirectionTerms{
				AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(2), MaxOutstandingPostpaid: decimal.NewFromInt(10),
			},
		},
	})
	_, _ = s.loc.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID)

	return s, crA.ID, crB.ID, domA.ID, domB.ID, integ.ID, wBInd.ID
}

func TestBarterExchangeLifecycleLockPrepAndAtomicCallIn(t *testing.T) {
	s, crA, crB, domA, domB, integID, wBIndID := setupBarterFixture(t)
	ctx := context.Background()

	// Configure Position Purchasing with 2 rules: first (3) succeeds, second (9) exceeds max 10 (3+9=12) and fails
	_, _ = s.barter.UpsertPositionPurchasingConfig(ctx, crB, integID, domB, domA, true, []models.PositionPurchaseRule{
		{Quantity: "3", ReferenceType: "localized-integration", ReferenceID: "pp-1"},
		{Quantity: "9", ReferenceType: "localized-integration", ReferenceID: "pp-2"},
	})

	// A initiates BarterExchange requesting 2 A-Credit (= 1 B-Credit)
	ex, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate failed: %v", err)
	}
	if ex.Status != models.BarterStatusReadyForCallIn || !ex.ConvertedAmount.Equal(decimal.NewFromInt(1)) {
		t.Fatalf("unexpected exchange after prep: %+v", ex)
	}

	// Verify essential Reservation only (no optional Reservation since no Wallet Balancing config)
	resList, _ := s.barter.ListReservations(ctx, crA, ex.ID)
	if len(resList) != 1 || resList[0].Kind != models.ReservationKindEssential {
		t.Fatalf("expected 1 essential reservation, got %+v", resList)
	}

	// Verify Position Purchasing outcomes: 1 succeeded (3), 1 failed (9)
	prepStatus, _ := s.barter.GetPreparationStatus(ctx, crB, ex.ID)
	if len(prepStatus.PositionPurchasingOutcomes) != 2 ||
		prepStatus.PositionPurchasingOutcomes[0].OutcomeStatus != models.ObligationOutcomeSucceeded ||
		prepStatus.PositionPurchasingOutcomes[1].OutcomeStatus != models.ObligationOutcomeFailed {
		t.Fatalf("unexpected prep outcomes: %+v", prepStatus.PositionPurchasingOutcomes)
	}

	// Verify B-Credit balance lock (5 - 1 locked = 4 available): concurrent Usage of 4.5 fails
	if _, err := s.use.Create(ctx, crB, usage.CreateInput{
		DomainID: domB, WalletID: wBIndID, Quantity: "4.5",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-lock"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict spending locked balance, got %v", err)
	}

	// A cannot call in; only B can call in
	if _, err := s.barter.CallIn(ctx, crA, ex.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when A calls in, got %v", err)
	}

	// B calls in -> succeeds atomically!
	doneEx, err := s.barter.CallIn(ctx, crB, ex.ID)
	if err != nil || doneEx.Status != models.BarterStatusExecuted {
		t.Fatalf("CallIn failed: %v %+v", err, doneEx)
	}

	// Second call-in is idempotent: returns executed exchange without recording a new attempt or re-executing obligations
	idemEx, err := s.barter.CallIn(ctx, crB, ex.ID)
	if err != nil || idemEx.Status != models.BarterStatusExecuted {
		t.Fatalf("expected idempotent CallIn to return executed exchange, got err=%v ex=%+v", err, idemEx)
	}
	attemptsAfterIdem, _ := s.barter.ListCallInAttempts(ctx, crB, ex.ID)
	if len(attemptsAfterIdem) != 1 {
		t.Fatalf("expected 1 call-in attempt after idempotent retry, got %d", len(attemptsAfterIdem))
	}

	// Integrated wallet in A: 3 purchased - 2 used = 1; B holder wallet: 5 - 1 used = 4
	intBal, _ := s.wal.GetBalance(ctx, crA, ex.IntegratedWalletID)
	partBal, _ := s.wal.GetBalance(ctx, crB, wBIndID)
	if !intBal.AvailableBalance.Equal(decimal.NewFromInt(1)) || !partBal.AvailableBalance.Equal(decimal.NewFromInt(4)) {
		t.Fatalf("unexpected post-execution balances: int=%s part=%s", intBal.AvailableBalance.String(), partBal.AvailableBalance.String())
	}
}

func TestBarterExchangeWalletBalancingRollbackRetryCancelAndExpiry(t *testing.T) {
	s, crA, crB, domA, domB, integID, wBIndID := setupBarterFixture(t)
	ctx := context.Background()

	// Configure a Wallet Balancing Obligation (amount 10 against ParticipatingWalletID which only has 5) that will fail
	_, _ = s.barter.UpsertWalletBalancingConfig(ctx, crB, integID, domB, true, false, []models.WalletBalancingRule{
		{Amount: "10", ReferenceType: models.ReferenceTypeBarter, ReferenceID: "wb-1"},
	})
	// Also fund integrated wallet in A with 10 so Barter Obligation itself would succeed
	iw, _ := s.loc.EstablishOrGetIntegratedWallet(ctx, crB, integID, domB, domA)
	_, _ = s.pos.Create(ctx, crA, position.CreateInput{DomainID: domA, WalletID: iw.ID, Quantity: "10"})

	ex, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate: %v", err)
	}

	// Both essential and optional Reservations exist
	resList, _ := s.barter.ListReservations(ctx, crB, ex.ID)
	if len(resList) != 2 {
		t.Fatalf("expected 2 reservations (essential + optional), got %d", len(resList))
	}

	// CallIn fails because Wallet Balancing Obligation fails -> entire call-in rolls back (integrated wallet still has 10!)
	if _, err := s.barter.CallIn(ctx, crB, ex.ID); err == nil {
		t.Fatalf("expected CallIn to fail due to wallet balancing obligation")
	}
	intBal, _ := s.wal.GetBalance(ctx, crA, iw.ID)
	if !intBal.AvailableBalance.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("expected integrated wallet balance 10 preserved after rollback, got %s", intBal.AvailableBalance.String())
	}
	attempts, _ := s.barter.ListCallInAttempts(ctx, crB, ex.ID)
	if len(attempts) != 1 || attempts[0].Outcome != models.TrialOutcomeFailed {
		t.Fatalf("expected 1 failed call-in attempt recorded, got %+v", attempts)
	}

	// Fund ParticipatingWalletID with 10 -> retry CallIn succeeds!
	_, _ = s.pos.Create(ctx, crB, position.CreateInput{DomainID: domB, WalletID: wBIndID, Quantity: "10"})
	if done, err := s.barter.CallIn(ctx, crB, ex.ID); err != nil || done.Status != models.BarterStatusExecuted {
		t.Fatalf("retry CallIn failed: %v %+v", err, done)
	}
	// Reset wBIndID balance back to 4 (5+10 - 1 barter - 10 balancing = 4) for remaining assertions
	// Balance after ex: 5 + 10 - 1 - 10 = 4!
	// Disable WalletBalancingConfig for ex2 and ex3
	_, _ = s.barter.UpsertWalletBalancingConfig(ctx, crB, integID, domB, false, false, nil)

	// Test Cancellation: B cannot cancel, A can cancel and lock is released
	ex2, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate ex2: %v", err)
	}
	if _, err := s.barter.Cancel(ctx, crB, ex2.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when B cancels, got %v", err)
	}
	if cancelled, err := s.barter.Cancel(ctx, crA, ex2.ID); err != nil || cancelled.Status != models.BarterStatusCancelled {
		t.Fatalf("Cancel ex2 failed: %v %+v", err, cancelled)
	}
	// Balance lock released: holder-b1 has 5 - 1 (from ex) = 4 available
	partBal, _ := s.wal.GetBalance(ctx, crB, wBIndID)
	if !partBal.AvailableBalance.Equal(decimal.NewFromInt(4)) {
		t.Fatalf("expected balance 4 after cancellation released lock, got %s", partBal.AvailableBalance.String())
	}

	// Test Expiration: past deadline cannot be called in and releases lock
	ex3, _ := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	s.barterSt.mu.Lock()
	stored := s.barterSt.exchanges[ex3.ID]
	past := time.Now().UTC().Add(-1 * time.Minute)
	stored.ExpiresAt = &past
	s.barterSt.exchanges[ex3.ID] = stored
	s.barterSt.mu.Unlock()

	if _, err := s.barter.CallIn(ctx, crB, ex3.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict calling in expired exchange, got %v", err)
	}
	partBalAfterExp, _ := s.wal.GetBalance(ctx, crB, wBIndID)
	if !partBalAfterExp.AvailableBalance.Equal(decimal.NewFromInt(4)) {
		t.Fatalf("expected balance 4 after expiration released lock, got %s", partBalAfterExp.AvailableBalance.String())
	}

	// Test DefaultBalancing: true generates a WalletBalancingRule with Amount = ex.ConvertedAmount (1) against ParticipatingWalletID
	_, _ = s.barter.UpsertWalletBalancingConfig(ctx, crB, integID, domB, true, true, nil)

	exDef, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate exDef: %v", err)
	}
	if _, err := s.barter.CallIn(ctx, crB, exDef.ID); err != nil {
		t.Fatalf("CallIn exDef: %v", err)
	}
	// 4 - 1 (barter) - 1 (default balancing) = 2
	defWalBal, _ := s.wal.GetBalance(ctx, crB, wBIndID)
	if !defWalBal.AvailableBalance.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("expected participating wallet balance 2 (4 - 1 barter - 1 default balancing), got %s", defWalBal.AvailableBalance.String())
	}

	// Test terminated_settling: allows BarterExchange using existing integrated wallet balance (10)
	// without generating PositionPurchasing obligations, and rejects when integrated wallet cannot afford it.
	_, _ = s.barter.UpsertWalletBalancingConfig(ctx, crB, integID, domB, false, false, nil)
	_, _ = s.barter.UpsertPositionPurchasingConfig(ctx, crB, integID, domB, domA, true, []models.PositionPurchaseRule{{Quantity: "5"}})
	_, _ = s.loc.ProposeTermination(ctx, crA, integID, domA)
	if _, err := s.loc.AcceptTermination(ctx, crB, integID, domB); err != nil {
		t.Fatalf("AcceptTermination: %v", err)
	}

	// Integrated wallet has 10; requesting 4 succeeds with 0 PositionPurchasing obligations
	exSettle, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "4",
	})
	if err != nil {
		t.Fatalf("Initiate during terminated_settling failed: %v", err)
	}
	prepSettle, _ := s.barter.GetPreparationStatus(ctx, crA, exSettle.ID)
	if len(prepSettle.PositionPurchasingOutcomes) != 0 {
		t.Fatalf("expected 0 PositionPurchasing obligations during terminated_settling, got %d", len(prepSettle.PositionPurchasingOutcomes))
	}
	if _, err := s.barter.CallIn(ctx, crB, exSettle.ID); err != nil {
		t.Fatalf("CallIn during terminated_settling failed: %v", err)
	}

	// Integrated wallet now has 6; requesting 8 during terminated_settling is rejected
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "8",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict when integrated wallet cannot afford barter during terminated_settling, got %v", err)
	}
}

func TestBarterExchangeComprehensiveNegativeAndEdgePaths(t *testing.T) {
	s, crA, crB, domA, domB, integID, wBIndID := setupBarterFixture(t)
	ctx := context.Background()
	crC, _, _, _ := s.cr.CreateCreator(ctx, "Creator C", "k")

	// 1. Initiation rejections leave 0 exchanges and 0 locks
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "0",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for 0 requested_amount, got %v", err)
	}
	badTTL := int64(5) // below min 30
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "1", TTLSeconds: &badTTL,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for out-of-bounds TTL, got %v", err)
	}
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "not-in-onboard", RequestedAmount: "1",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for ineligible holder, got %v", err)
	}
	if _, err := s.barter.Initiate(ctx, crC.ID, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "1",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-participant initiator, got %v", err)
	}
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "100", // converts to 50 > balance 5
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for insufficient holder balance, got %v", err)
	}

	s.barterSt.mu.Lock()
	exCount, lockCount := len(s.barterSt.exchanges), len(s.barterSt.locks)
	s.barterSt.mu.Unlock()
	if exCount != 0 || lockCount != 0 {
		t.Fatalf("failed initiations leaked state: exchanges=%d locks=%d", exCount, lockCount)
	}

	// Suspended integration rejects Initiate
	_, _ = s.loc.Suspend(ctx, crA, integID, domA)
	if _, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on suspended integration, got %v", err)
	}
	_, _ = s.loc.Reactivate(ctx, crA, integID, domA)

	// 2. Auto-retry scheduling on failed CallIn (insufficient integrated wallet balance)
	_, _ = s.barter.UpsertAutoCallInConfig(ctx, crB, integID, domB, true, []int64{10, 20}, 2)
	exRetry, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate exRetry: %v", err)
	}
	if exRetry.Status != models.BarterStatusReadyForCallIn || exRetry.RetryAttemptCount != 1 || exRetry.NextRetryAt == nil {
		t.Fatalf("expected failed auto call-in to schedule retry 1, got %+v", exRetry)
	}

	// Non-owner inspection & config calls rejected
	if _, err := s.barter.Get(ctx, crC.ID, exRetry.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner Get, got %v", err)
	}
	if _, err := s.barter.ListCallInAttempts(ctx, crC.ID, exRetry.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner ListCallInAttempts, got %v", err)
	}
	if _, err := s.barter.UpsertAutoCallInConfig(ctx, crC.ID, integID, domB, false, nil, 0); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner UpsertAutoCallInConfig, got %v", err)
	}

	// Cancel after failed call-in succeeds, preserves attempt, releases lock, and blocks future call-in
	cancelled, err := s.barter.Cancel(ctx, crA, exRetry.ID)
	if err != nil || cancelled.Status != models.BarterStatusCancelled {
		t.Fatalf("Cancel after failed call-in failed: %v %+v", err, cancelled)
	}
	if _, err := s.barter.CallIn(ctx, crB, exRetry.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict calling in cancelled exchange, got %v", err)
	}
	if _, err := s.barter.Cancel(ctx, crA, exRetry.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict cancelling already cancelled exchange, got %v", err)
	}
	balAfterCancel, _ := s.wal.GetBalance(ctx, crB, wBIndID)
	if !balAfterCancel.AvailableBalance.Equal(decimal.NewFromInt(5)) {
		t.Fatalf("expected full balance 5 restored after cancel, got %s", balAfterCancel.AvailableBalance.String())
	}
}

func TestBarterExchangeProcessDueAutoCallIns(t *testing.T) {
	ctx := context.Background()
	s, crA, crB, domA, domB, integID, _ := setupBarterFixture(t)
	_, _ = s.barter.UpsertAutoCallInConfig(ctx, crB, integID, domB, true, []int64{5, 10}, 2)

	// Initiate with 0 balance in integrated wallet -> initial automatic call-in fails and schedules retry 1
	ex, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate: %v", err)
	}
	if ex.Status != models.BarterStatusReadyForCallIn || ex.RetryAttemptCount != 1 || ex.NextRetryAt == nil {
		t.Fatalf("expected retry 1 scheduled, got %+v", ex)
	}

	// Not due yet -> ProcessDueAutoCallIns should process 0, and List DueCallInOnly should return 0
	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err != nil || n != 0 {
		t.Fatalf("expected 0 due before retry time, got %d err=%v", n, err)
	}
	dueBefore, err := s.barter.List(ctx, crB, barterrepo.ExchangeFilter{PurchasingDomainID: domB, DueCallInOnly: true})
	if err != nil || len(dueBefore.Items) != 0 {
		t.Fatalf("expected 0 due items before retry time, got %+v err=%v", dueBefore, err)
	}

	// Backdate NextRetryAt so it becomes due, without funding -> ProcessDueAutoCallIns fails and advances to retry 2
	past := time.Now().UTC().Add(-2 * time.Second)
	s.barterSt.mu.Lock()
	stored := s.barterSt.exchanges[ex.ID]
	stored.NextRetryAt = &past
	s.barterSt.exchanges[ex.ID] = stored
	s.barterSt.mu.Unlock()

	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err != nil || n != 0 {
		t.Fatalf("expected 0 succeeded when still unfunded, got %d err=%v", n, err)
	}
	afterFail2, _ := s.barter.Get(ctx, crB, ex.ID)
	if afterFail2.RetryAttemptCount != 2 || afterFail2.NextRetryAt == nil {
		t.Fatalf("expected retry attempt 2 scheduled, got %+v", afterFail2)
	}

	// Fund integrated wallet and backdate NextRetryAt -> List DueCallInOnly returns 1 and ProcessDueAutoCallIns executes it
	wAInteg, err := s.loc.EstablishOrGetIntegratedWallet(ctx, crB, integID, domB, domA)
	if err != nil {
		t.Fatalf("EstablishOrGetIntegratedWallet: %v", err)
	}
	_, _ = s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: wAInteg.ID, Quantity: "20",
	})
	s.barterSt.mu.Lock()
	stored = s.barterSt.exchanges[ex.ID]
	stored.NextRetryAt = &past
	s.barterSt.exchanges[ex.ID] = stored
	s.barterSt.mu.Unlock()

	dueNow, err := s.barter.List(ctx, crB, barterrepo.ExchangeFilter{PurchasingDomainID: domB, DueCallInOnly: true})
	if err != nil || len(dueNow.Items) != 1 || dueNow.Items[0].ID != ex.ID {
		t.Fatalf("expected 1 due item, got %+v err=%v", dueNow, err)
	}

	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err != nil || n != 1 {
		t.Fatalf("expected 1 succeeded after funding, got %d err=%v", n, err)
	}
	done, _ := s.barter.Get(ctx, crB, ex.ID)
	if done.Status != models.BarterStatusExecuted || done.NextRetryAt != nil {
		t.Fatalf("expected executed with cleared NextRetryAt, got %+v", done)
	}
	attempts, _ := s.barter.ListCallInAttempts(ctx, crB, ex.ID)
	if len(attempts) != 3 || attempts[0].Outcome != models.TrialOutcomeFailed || attempts[1].Outcome != models.TrialOutcomeFailed || attempts[2].Outcome != models.TrialOutcomeSucceeded {
		t.Fatalf("expected 2 failed + 1 succeeded automatic attempts, got %+v", attempts)
	}
}

func TestBarterExchangeAutoCallInWorkerEdgeAndNegativePaths(t *testing.T) {
	ctx := context.Background()
	s, crA, crB, domA, domB, integID, wBIndID := setupBarterFixture(t)

	// 1. Nil context rejected & nil Container.Shutdown() is safe
	if err := s.barter.RunAutoCallInWorker(nil, time.Millisecond, 10); err == nil {
		t.Fatalf("expected error for nil context")
	}
	var nilContainer *services.Container
	nilContainer.Shutdown()

	// 2. Store error propagation + pre-cancelled context
	s.barterSt.mu.Lock()
	s.barterSt.listDueErr = errors.New("simulated db outage")
	s.barterSt.mu.Unlock()
	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err == nil || n != 0 {
		t.Fatalf("expected store error from ProcessDueAutoCallIns, got n=%d err=%v", n, err)
	}
	s.barterSt.mu.Lock()
	s.barterSt.listDueErr = nil
	s.barterSt.mu.Unlock()

	// Configure auto-call-in with maxRetries=1
	_, _ = s.barter.UpsertAutoCallInConfig(ctx, crB, integID, domB, true, []int64{5}, 1)

	// Exchange 1: max retries exhausted after 1 worker retry (remains unfunded)
	exMax, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate exMax: %v", err)
	}

	// Exchange 2: due but already expired -> worker expires it and releases lock
	exExp, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate exExp: %v", err)
	}

	// Exchange 3: due and will succeed in the same batch after integrated wallet is funded
	exOK, err := s.barter.Initiate(ctx, crA, barter_exchange.InitiateInput{
		IntegrationID: integID, ParticipatingHolderID: "holder-b1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate exOK: %v", err)
	}

	past := time.Now().UTC().Add(-2 * time.Second)
	s.barterSt.mu.Lock()
	m1 := s.barterSt.exchanges[exMax.ID]
	m1.NextRetryAt = &past
	s.barterSt.exchanges[exMax.ID] = m1

	m2 := s.barterSt.exchanges[exExp.ID]
	m2.NextRetryAt = &past
	m2.ExpiresAt = &past
	s.barterSt.exchanges[exExp.ID] = m2

	m3 := s.barterSt.exchanges[exOK.ID]
	m3.NextRetryAt = &past
	s.barterSt.exchanges[exOK.ID] = m3
	s.barterSt.mu.Unlock()

	// Pre-cancelled context stops before executing due items
	cancelledCtx, cancelNow := context.WithCancel(ctx)
	cancelNow()
	if _, err := s.barter.ProcessDueAutoCallIns(cancelledCtx, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on cancelled ctx, got %v", err)
	}

	// Fund integrated wallet with enough for exOK (2) only? Wait: exMax and exOK both request 2,
	// so if we fund 2 and exMax runs before exOK in map iteration order, exMax would consume it!
	// Instead, test mixed-batch isolation deterministically: exExp (expired) + exOK (funded) -> exExp fails/expires, exOK succeeds,
	// and test exMax exhaustion separately right after.
	s.barterSt.mu.Lock()
	m1.NextRetryAt = nil // hold exMax briefly while testing exExp + exOK
	s.barterSt.exchanges[exMax.ID] = m1
	s.barterSt.mu.Unlock()

	wAInteg, err := s.loc.EstablishOrGetIntegratedWallet(ctx, crB, integID, domB, domA)
	if err != nil {
		t.Fatalf("EstablishOrGetIntegratedWallet: %v", err)
	}
	_, _ = s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: wAInteg.ID, Quantity: "2",
	})

	// Mixed batch: exExp expires + releases lock; exOK executes
	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err != nil || n != 1 {
		t.Fatalf("expected 1 succeeded in mixed batch (exExp expired, exOK succeeded), got n=%d err=%v", n, err)
	}
	gotExp, _ := s.barter.Get(ctx, crB, exExp.ID)
	if gotExp.Status != models.BarterStatusExpired || gotExp.NextRetryAt != nil {
		t.Fatalf("expected exExp expired with nil NextRetryAt, got %+v", gotExp)
	}
	gotOK, _ := s.barter.Get(ctx, crB, exOK.ID)
	if gotOK.Status != models.BarterStatusExecuted || gotOK.NextRetryAt != nil {
		t.Fatalf("expected exOK executed with nil NextRetryAt, got %+v", gotOK)
	}

	// Now restore exMax's due retry with 0 remaining integrated balance -> fails and exhausts MaxRetries (NextRetryAt cleared)
	s.barterSt.mu.Lock()
	m1.NextRetryAt = &past
	s.barterSt.exchanges[exMax.ID] = m1
	s.barterSt.mu.Unlock()

	if n, err := s.barter.ProcessDueAutoCallIns(ctx, 10); err != nil || n != 0 {
		t.Fatalf("expected 0 succeeded for exhausted exMax, got n=%d err=%v", n, err)
	}
	gotMax, _ := s.barter.Get(ctx, crB, exMax.ID)
	if gotMax.NextRetryAt != nil || gotMax.RetryAttemptCount != 1 {
		t.Fatalf("expected exMax NextRetryAt cleared after exhausting maxRetries=1, got %+v", gotMax)
	}
	dueAfterExhaust, _ := s.barter.List(ctx, crB, barterrepo.ExchangeFilter{PurchasingDomainID: domB, DueCallInOnly: true})
	if len(dueAfterExhaust.Items) != 0 {
		t.Fatalf("expected 0 due items after exhaustion, got %+v", dueAfterExhaust.Items)
	}

	// 3. RunAutoCallInWorker survives store error tick, executes due item on next tick, and shuts down gracefully
	_, _ = s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: wAInteg.ID, Quantity: "2",
	})
	_, _ = s.pos.Create(ctx, crB, position.CreateInput{
		DomainID: domB, WalletID: wBIndID, Quantity: "5",
	})
	// Re-arm exMax for a worker tick test
	s.barterSt.mu.Lock()
	m1 = s.barterSt.exchanges[exMax.ID]
	m1.NextRetryAt = &past
	s.barterSt.exchanges[exMax.ID] = m1
	s.barterSt.listDueErr = errors.New("transient tick error")
	s.barterSt.mu.Unlock()

	wCtx, wCancel := context.WithCancel(ctx)
	wDone := make(chan error, 1)
	go func() {
		wDone <- s.barter.RunAutoCallInWorker(wCtx, 15*time.Millisecond, 10)
	}()

	time.Sleep(35 * time.Millisecond)
	s.barterSt.mu.Lock()
	s.barterSt.listDueErr = nil
	s.barterSt.mu.Unlock()

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		cur, _ := s.barter.Get(ctx, crB, exMax.ID)
		if cur.Status == models.BarterStatusExecuted {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	cur, _ := s.barter.Get(ctx, crB, exMax.ID)
	if cur.Status != models.BarterStatusExecuted {
		wCancel()
		t.Fatalf("expected worker tick to execute exMax after transient error cleared, got %+v", cur)
	}
	wCancel()
	select {
	case err := <-wDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from worker shutdown, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("worker did not exit cleanly after context cancel")
	}
}
