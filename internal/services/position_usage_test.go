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
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage/repositories"
	posrepo "wallet-base/internal/storage/repositories/position"
	userepo "wallet-base/internal/storage/repositories/usage"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

type acctMem struct {
	*memStore
	txMu      sync.Mutex
	positions map[string]models.Position
	usages    map[string]models.Usage
}

func newAcctMem() *acctMem {
	return &acctMem{
		memStore:  newMemStore(),
		positions: make(map[string]models.Position),
		usages:    make(map[string]models.Usage),
	}
}

// RunInTx serializes transactions for concurrency-safe mock testing (simulating row locks).
func (m *acctMem) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	m.txMu.Lock()
	defer m.txMu.Unlock()
	return fn(ctx)
}

type memPosStore struct{ *acctMem }

func (p *memPosStore) Save(_ context.Context, dto posrepo.SavePositionDTO) (*models.Position, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos := models.Position{
		ID: dto.ID, DomainID: dto.DomainID, WalletID: dto.WalletID,
		CustomValueID: dto.CustomValueID, Quantity: dto.Quantity,
		Settled: false, Reference: dto.Reference, CreatedAt: time.Now().UTC(),
	}
	p.positions[pos.ID] = pos
	return &pos, nil
}
func (p *memPosStore) FindByID(_ context.Context, id string) (*models.Position, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos, ok := p.positions[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &pos, nil
}
func (p *memPosStore) FindByFilter(_ context.Context, filter posrepo.PositionFilter) (*repositories.PaginationDTO[*models.Position], error) {
	all, err := p.FindAllByFilter(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	return &repositories.PaginationDTO[*models.Position]{
		Items: all,
		Meta:  repositories.PaginationMeta{Total: int64(len(all)), TotalPages: 1, Page: 1, Size: len(all)},
	}, nil
}
func (p *memPosStore) FindAllByFilter(_ context.Context, filter posrepo.PositionFilter) ([]*models.Position, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []*models.Position
	for _, pos := range p.positions {
		if filter.DomainID != "" && pos.DomainID != filter.DomainID {
			continue
		}
		if filter.WalletID != "" && pos.WalletID != filter.WalletID {
			continue
		}
		if len(filter.WalletIDs) > 0 {
			found := false
			for _, wid := range filter.WalletIDs {
				if pos.WalletID == wid {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if filter.Settled != nil && pos.Settled != *filter.Settled {
			continue
		}
		if filter.ReferenceType != "" && (pos.Reference == nil || string(pos.Reference.Type) != filter.ReferenceType) {
			continue
		}
		if filter.ReferenceID != "" && (pos.Reference == nil || pos.Reference.ReferenceID != filter.ReferenceID) {
			continue
		}
		cp := pos
		out = append(out, &cp)
	}
	return out, nil
}
func (p *memPosStore) Update(context.Context, posrepo.SavePositionDTO) error { return nil }
func (p *memPosStore) Delete(context.Context, string) error                 { return nil }
func (p *memPosStore) MarkSettled(_ context.Context, id string) (*models.Position, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos, ok := p.positions[id]
	if !ok {
		return nil, false, models.ErrNotFound
	}
	if pos.Settled {
		return &pos, true, nil
	}
	now := time.Now().UTC()
	pos.Settled = true
	pos.SettledAt = &now
	p.positions[id] = pos
	return &pos, false, nil
}
func (p *memPosStore) SumByWallet(_ context.Context, walletID string) (decimal.Decimal, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	sum := decimal.Zero
	for _, pos := range p.positions {
		if pos.WalletID == walletID {
			sum = sum.Add(pos.Quantity)
		}
	}
	return sum, nil
}

type memUseStore struct{ *acctMem }

func (u *memUseStore) Save(_ context.Context, dto userepo.SaveUsageDTO) (*models.Usage, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	rec := models.Usage{
		ID: dto.ID, DomainID: dto.DomainID, WalletID: dto.WalletID,
		CustomValueID: dto.CustomValueID, Quantity: dto.Quantity,
		Reference: dto.Reference, CreatedAt: time.Now().UTC(),
	}
	u.usages[rec.ID] = rec
	return &rec, nil
}
func (u *memUseStore) FindByID(_ context.Context, id string) (*models.Usage, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	rec, ok := u.usages[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &rec, nil
}
func (u *memUseStore) FindByFilter(_ context.Context, filter userepo.UsageFilter) (*repositories.PaginationDTO[*models.Usage], error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	var out []*models.Usage
	for _, rec := range u.usages {
		if filter.DomainID != "" && rec.DomainID != filter.DomainID {
			continue
		}
		if filter.WalletID != "" && rec.WalletID != filter.WalletID {
			continue
		}
		cp := rec
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.Usage]{
		Items: out,
		Meta:  repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}
func (u *memUseStore) Update(context.Context, userepo.SaveUsageDTO) error { return nil }
func (u *memUseStore) Delete(context.Context, string) error              { return nil }
func (u *memUseStore) SumByWallet(_ context.Context, walletID string) (decimal.Decimal, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	sum := decimal.Zero
	for _, rec := range u.usages {
		if rec.WalletID == walletID {
			sum = sum.Add(rec.Quantity)
		}
	}
	return sum, nil
}
func (u *memUseStore) FindAccountingHistory(_ context.Context, filter userepo.AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	var out []*models.AccountingRecord
	for _, p := range u.positions {
		if filter.WalletID != "" && p.WalletID != filter.WalletID {
			continue
		}
		s := p.Settled
		out = append(out, &models.AccountingRecord{
			RecordType: models.AccountingRecordTypePosition, ID: p.ID, DomainID: p.DomainID,
			WalletID: p.WalletID, CustomValueID: p.CustomValueID, Quantity: p.Quantity,
			Settled: &s, SettledAt: p.SettledAt, Reference: p.Reference, CreatedAt: p.CreatedAt,
		})
	}
	for _, rec := range u.usages {
		if filter.WalletID != "" && rec.WalletID != filter.WalletID {
			continue
		}
		ref := rec.Reference
		out = append(out, &models.AccountingRecord{
			RecordType: models.AccountingRecordTypeUsage, ID: rec.ID, DomainID: rec.DomainID,
			WalletID: rec.WalletID, CustomValueID: rec.CustomValueID, Quantity: rec.Quantity,
			Reference: &ref, CreatedAt: rec.CreatedAt,
		})
	}
	return &repositories.PaginationDTO[*models.AccountingRecord]{
		Items: out,
		Meta:  repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}

type memAcctWalletStore struct {
	*acctMem
	memWalletStore
}

func (w *memAcctWalletStore) FindByFilter(_ context.Context, filter walletrepo.WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
	w.acctMem.mu.Lock()
	defer w.acctMem.mu.Unlock()
	ownerSet := make(map[string]struct{}, len(filter.OwnerIDs))
	for _, oid := range filter.OwnerIDs {
		ownerSet[oid] = struct{}{}
	}
	var out []*models.Wallet
	for _, wal := range w.acctMem.wallets {
		if filter.DomainID != "" && wal.DomainID != filter.DomainID {
			continue
		}
		if filter.OwnerType != nil && wal.OwnerType != *filter.OwnerType {
			continue
		}
		if filter.OwnerID != "" && wal.OwnerID != filter.OwnerID {
			continue
		}
		if len(ownerSet) > 0 {
			if _, ok := ownerSet[wal.OwnerID]; !ok {
				continue
			}
		}
		if filter.Status != nil && wal.Status != *filter.Status {
			continue
		}
		if filter.CreatedAfter != nil && wal.CreatedAt.Before(*filter.CreatedAfter) {
			continue
		}
		if filter.CreatedBefore != nil && wal.CreatedAt.After(*filter.CreatedBefore) {
			continue
		}
		if filter.UpdatedAfter != nil && wal.UpdatedAt.Before(*filter.UpdatedAfter) {
			continue
		}
		if filter.UpdatedBefore != nil && wal.UpdatedAt.After(*filter.UpdatedBefore) {
			continue
		}
		if filter.MinBalance != nil || filter.MaxBalance != nil {
			pos, use := decimal.Zero, decimal.Zero
			for _, p := range w.acctMem.positions {
				if p.WalletID == wal.ID {
					pos = pos.Add(p.Quantity)
				}
			}
			for _, u := range w.acctMem.usages {
				if u.WalletID == wal.ID {
					use = use.Add(u.Quantity)
				}
			}
			bal := pos.Sub(use)
			if filter.MinBalance != nil && bal.LessThan(*filter.MinBalance) {
				continue
			}
			if filter.MaxBalance != nil && bal.GreaterThan(*filter.MaxBalance) {
				continue
			}
		}
		cp := wal
		out = append(out, &cp)
	}
	return &repositories.PaginationDTO[*models.Wallet]{
		Items: out,
		Meta:  repositories.PaginationMeta{Total: int64(len(out)), TotalPages: 1, Page: 1, Size: len(out)},
	}, nil
}

func (w *memAcctWalletStore) GetWalletBalance(_ context.Context, walletID string) (decimal.Decimal, error) {
	w.acctMem.mu.Lock()
	defer w.acctMem.mu.Unlock()
	pos := decimal.Zero
	for _, p := range w.acctMem.positions {
		if p.WalletID == walletID {
			pos = pos.Add(p.Quantity)
		}
	}
	use := decimal.Zero
	for _, u := range w.acctMem.usages {
		if u.WalletID == walletID {
			use = use.Add(u.Quantity)
		}
	}
	return pos.Sub(use), nil
}

func (w *memAcctWalletStore) GetDomainAggregateBalance(_ context.Context, domainID string) (decimal.Decimal, error) {
	w.acctMem.mu.Lock()
	defer w.acctMem.mu.Unlock()
	pos := decimal.Zero
	for _, p := range w.acctMem.positions {
		if p.DomainID == domainID {
			pos = pos.Add(p.Quantity)
		}
	}
	use := decimal.Zero
	for _, u := range w.acctMem.usages {
		if u.DomainID == domainID {
			use = use.Add(u.Quantity)
		}
	}
	return pos.Sub(use), nil
}

type acctSuite struct {
	m   *acctMem
	cr  *creator.Service
	vu  *value_unit.Service
	cv  *custom_value.Service
	dom *domain.Service
	wal *wallet.Service
	pos *position.Service
	use *usage.Service
}

func newAcctSuite() *acctSuite {
	m := newAcctMem()
	auditSvc := audit.NewService(&memAuditStore{m.memStore})
	vuSt := &memVUStore{m.memStore}
	cvSt := &memCVStore{m.memStore}
	domSt := &memDomStore{m.memStore}
	walSt := &memAcctWalletStore{acctMem: m, memWalletStore: memWalletStore{m.memStore}}
	posSt := &memPosStore{m}
	useSt := &memUseStore{m}

	walSvc := wallet.NewService(walSt, domSt, m, auditSvc)
	walSvc.SetAccountingStores(posSt, useSt)

	return &acctSuite{
		m:   m,
		cr:  creator.NewService(&memCreatorStore{m.memStore}, &memCredStore{m.memStore}, m, auditSvc),
		vu:  value_unit.NewService(vuSt, m, auditSvc),
		cv:  custom_value.NewService(cvSt, vuSt, domSt, walSt, m, auditSvc),
		dom: domain.NewService(domSt, cvSt, walSt, m, auditSvc),
		wal: walSvc,
		pos: position.NewService(posSt, domSt, cvSt, walSt, m, auditSvc),
		use: usage.NewService(useSt, domSt, cvSt, walSt, m, auditSvc),
	}
}

func setupAcctFixture(t *testing.T) (*acctSuite, string, string, string, string) {
	t.Helper()
	ctx := context.Background()
	s := newAcctSuite()

	crA, _, _, err := s.cr.CreateCreator(ctx, "Creator A", "k")
	if err != nil {
		t.Fatalf("CreateCreator A: %v", err)
	}
	crB, _, _, err := s.cr.CreateCreator(ctx, "Creator B", "k")
	if err != nil {
		t.Fatalf("CreateCreator B: %v", err)
	}
	usd, err := s.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "USD", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Decimals: 2,
	})
	if err != nil {
		t.Fatalf("Create USD: %v", err)
	}
	cv, err := s.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "A-Credit", Name: "A Credit", BackingValueUnitID: usd.ID, BackingAmount: "1",
	})
	if err != nil {
		t.Fatalf("Create CV: %v", err)
	}
	domA, err := s.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Domain A",
	})
	if err != nil {
		t.Fatalf("Create Domain A: %v", err)
	}
	w1, err := s.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-1",
	})
	if err != nil {
		t.Fatalf("Create Wallet: %v", err)
	}
	return s, crA.ID, crB.ID, domA.ID, w1.ID
}

func TestPositionIssuanceSettlementAndBulk(t *testing.T) {
	s, crA, crB, domA, w1 := setupAcctFixture(t)
	ctx := context.Background()

	// Reject zero and negative quantities
	for _, badQty := range []string{"0", "-5", "abc"} {
		if _, err := s.pos.Create(ctx, crA, position.CreateInput{
			DomainID: domA, WalletID: w1, Quantity: badQty,
		}); !errors.Is(err, models.ErrValidation) {
			t.Fatalf("expected ErrValidation for quantity %q, got %v", badQty, err)
		}
	}

	// Non-owner cannot issue position
	if _, err := s.pos.Create(ctx, crB, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-owner position, got %v", err)
	}

	// Invalid reference rejected (including arbitrary non-predefined reference type)
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "arbitrary-custom-type", ReferenceID: "ref-1"},
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for arbitrary non-predefined reference type, got %v", err)
	}
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "BAD TYPE!", ReferenceID: "", URL: "not-a-url"},
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid reference, got %v", err)
	}

	// Valid Position without reference and with reference+URL
	p1, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "100",
	})
	if err != nil || p1.Settled {
		t.Fatalf("Create p1 failed: %v %+v", err, p1)
	}
	p2, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "50",
		Reference: &models.TypedReference{Type: "localized-integration", ReferenceID: "loc-1", URL: "https://example.com/loc-1"},
	})
	if err != nil || p2.Reference == nil || p2.Reference.URL != "https://example.com/loc-1" {
		t.Fatalf("Create p2 failed: %v %+v", err, p2)
	}

	// One-way settlement + idempotency
	settled1, err := s.pos.Settle(ctx, crA, p1.ID)
	if err != nil || !settled1.Settled || settled1.SettledAt == nil {
		t.Fatalf("Settle p1 failed: %v %+v", err, settled1)
	}
	settledAgain, err := s.pos.Settle(ctx, crA, p1.ID)
	if err != nil || !settledAgain.Settled {
		t.Fatalf("Idempotent settle failed: %v", err)
	}

	// Settlement does not change wallet balance
	bal, err := s.wal.GetBalance(ctx, crA, w1)
	if err != nil || !bal.AvailableBalance.Equal(decimal.NewFromInt(150)) {
		t.Fatalf("expected balance 150 after settlement, got %v %+v", err, bal)
	}

	// Bulk settle with one invalid ID and one valid unsettled position -> independent outcomes
	bulkRes, err := s.pos.BulkSettle(ctx, crA, position.BulkSettleInput{
		PositionIDs: []string{"non-existent-pos", p2.ID, p1.ID},
	})
	if err != nil || len(bulkRes.Outcomes) != 3 {
		t.Fatalf("BulkSettle failed: %v %+v", err, bulkRes)
	}
	if bulkRes.Outcomes[0].Status != "failed" || bulkRes.Outcomes[1].Status != "settled" || bulkRes.Outcomes[2].Status != "already_settled" {
		t.Fatalf("unexpected bulk outcomes: %+v", bulkRes.Outcomes)
	}

	// Bulk settle across multiple wallet_ids and domain+reference criteria
	w2, err := s.wal.Create(ctx, crA, wallet.CreateInput{
		DomainID: domA, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-2",
	})
	if err != nil {
		t.Fatalf("Create w2: %v", err)
	}
	p3, _ := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "batch-1"},
	})
	p4, _ := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w2.ID, Quantity: "20",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "batch-2"},
	})
	multiWalBulk, err := s.pos.BulkSettle(ctx, crA, position.BulkSettleInput{
		WalletIDs: []string{w1, w2.ID},
	})
	if err != nil || len(multiWalBulk.Outcomes) != 2 {
		t.Fatalf("multi-wallet BulkSettle failed: %v %+v", err, multiWalBulk)
	}

	p5, _ := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w2.ID, Quantity: "15",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "ref-filter-1"},
	})
	critBulk, err := s.pos.BulkSettle(ctx, crA, position.BulkSettleInput{
		DomainID: domA, ReferenceType: "coordination-cost", ReferenceID: "ref-filter-1",
	})
	if err != nil || len(critBulk.Outcomes) != 1 || critBulk.Outcomes[0].PositionID != p5.ID || critBulk.Outcomes[0].Status != "settled" {
		t.Fatalf("domain-criteria BulkSettle failed: %v %+v", err, critBulk)
	}
	_ = p3
	_ = p4
}

func TestUsageBalanceLifecycleAndConcurrency(t *testing.T) {
	s, crA, crB, domA, w1 := setupAcctFixture(t)
	ctx := context.Background()

	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "100",
	}); err != nil {
		t.Fatalf("Create position: %v", err)
	}

	// Missing reference rejected
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing usage reference, got %v", err)
	}

	// Zero and negative usage quantities rejected
	for _, badQty := range []string{"0", "-10", "not-a-num"} {
		if _, err := s.use.Create(ctx, crA, usage.CreateInput{
			DomainID: domA, WalletID: w1, Quantity: badQty,
			Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-bad"},
		}); !errors.Is(err, models.ErrValidation) {
			t.Fatalf("expected ErrValidation for usage quantity %q, got %v", badQty, err)
		}
	}

	// Invalid usage reference rejected
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "INVALID TYPE", ReferenceID: "", URL: "ftp://bad"},
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid usage reference, got %v", err)
	}

	// Non-owner rejected
	if _, err := s.use.Create(ctx, crB, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-1"},
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-owner usage, got %v", err)
	}

	// Valid usage
	u1, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "30",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-1"},
	})
	if err != nil || !u1.Quantity.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("Create usage failed: %v %+v", err, u1)
	}

	// Insufficient balance rejected and leaves balance unchanged
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "71",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-2"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for insufficient balance, got %v", err)
	}
	bal, _ := s.wal.GetBalance(ctx, crA, w1)
	if !bal.AvailableBalance.Equal(decimal.NewFromInt(70)) {
		t.Fatalf("expected balance 70, got %s", bal.AvailableBalance.String())
	}

	// Inactive wallet rejects both Position and Usage
	if _, err := s.wal.Deactivate(ctx, crA, w1); err != nil {
		t.Fatalf("Deactivate wallet: %v", err)
	}
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict issuing position to inactive wallet, got %v", err)
	}
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-3"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict recording usage on inactive wallet, got %v", err)
	}
	if _, err := s.wal.Activate(ctx, crA, w1); err != nil {
		t.Fatalf("Activate wallet: %v", err)
	}

	// Concurrent Usage attempts: 5 goroutines each requesting 25 against balance 70 -> at most 2 succeed (50 <= 70)
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := s.use.Create(ctx, crA, usage.CreateInput{
				DomainID: domA, WalletID: w1, Quantity: "25",
				Reference: &models.TypedReference{Type: "barter", ReferenceID: "b-concurrent"},
			})
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if successes != 2 {
		t.Fatalf("expected exactly 2 concurrent usages to succeed, got %d", successes)
	}
	finalBal, _ := s.wal.GetBalance(ctx, crA, w1)
	if !finalBal.AvailableBalance.Equal(decimal.NewFromInt(20)) {
		t.Fatalf("expected final balance 20, got %s", finalBal.AvailableBalance.String())
	}

	// Invalid custom value / domain blocks both Position and Usage
	domObj, _ := s.dom.Get(ctx, crA, domA)
	if _, err := s.cv.Invalidate(ctx, crA, domObj.CustomValueID, "broken"); err != nil {
		t.Fatalf("Invalidate CV: %v", err)
	}
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "5",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict issuing position in invalid domain/cv, got %v", err)
	}
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "5",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-inv"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict recording usage in invalid domain/cv, got %v", err)
	}
}
