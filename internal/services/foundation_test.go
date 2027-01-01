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
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage/repositories"
	auditrepo "wallet-base/internal/storage/repositories/audit_event"
	creatorrepo "wallet-base/internal/storage/repositories/creator"
	credrepo "wallet-base/internal/storage/repositories/creator_credential"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

type memStore struct {
	mu           sync.Mutex
	creators     map[string]models.Creator
	creds        map[string]models.CreatorCredential
	credByPrefix map[string]string
	valueUnits   map[string]models.ValueUnit
	vuByCode     map[string]string
	customValues map[string]models.CustomValue
	domains      map[string]models.Domain
	wallets      map[string]models.Wallet
	walletBal    map[string]decimal.Decimal
	audits       []models.AuditEvent
}

func newMemStore() *memStore {
	return &memStore{
		creators:     make(map[string]models.Creator),
		creds:        make(map[string]models.CreatorCredential),
		credByPrefix: make(map[string]string),
		valueUnits:   make(map[string]models.ValueUnit),
		vuByCode:     make(map[string]string),
		customValues: make(map[string]models.CustomValue),
		domains:      make(map[string]models.Domain),
		wallets:      make(map[string]models.Wallet),
		walletBal:    make(map[string]decimal.Decimal),
	}
}

func (m *memStore) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memAuditStore struct{ *memStore }

func (a *memAuditStore) Save(_ context.Context, dto auditrepo.SaveAuditEventDTO) (*models.AuditEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ev := models.AuditEvent{
		ID: dto.ID, CreatorID: dto.CreatorID, DomainID: dto.DomainID,
		ResourceType: dto.ResourceType, ResourceID: dto.ResourceID,
		Operation: dto.Operation, ActorType: dto.ActorType, ActorID: dto.ActorID,
		Metadata: dto.Metadata, CreatedAt: time.Now().UTC(),
	}
	a.audits = append(a.audits, ev)
	return &ev, nil
}
func (a *memAuditStore) FindByID(context.Context, string) (*models.AuditEvent, error) {
	return nil, models.ErrNotFound
}
func (a *memAuditStore) FindByFilter(context.Context, auditrepo.AuditEventFilter) (*repositories.PaginationDTO[*models.AuditEvent], error) {
	return &repositories.PaginationDTO[*models.AuditEvent]{}, nil
}
func (a *memAuditStore) Update(context.Context, auditrepo.SaveAuditEventDTO) error { return nil }
func (a *memAuditStore) Delete(context.Context, string) error                     { return nil }

type memCreatorStore struct{ *memStore }

func (c *memCreatorStore) Save(_ context.Context, dto creatorrepo.SaveCreatorDTO) (*models.Creator, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now().UTC()
	cr := models.Creator{ID: dto.ID, Name: dto.Name, Status: dto.Status, CreatedAt: now, UpdatedAt: now}
	c.creators[cr.ID] = cr
	return &cr, nil
}
func (c *memCreatorStore) FindByID(_ context.Context, id string) (*models.Creator, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr, ok := c.creators[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cr, nil
}
func (c *memCreatorStore) FindByFilter(context.Context, creatorrepo.CreatorFilter) (*repositories.PaginationDTO[*models.Creator], error) {
	return &repositories.PaginationDTO[*models.Creator]{}, nil
}
func (c *memCreatorStore) Update(context.Context, creatorrepo.SaveCreatorDTO) error { return nil }
func (c *memCreatorStore) Delete(context.Context, string) error                     { return nil }

type memCredStore struct{ *memStore }

func (c *memCredStore) Save(_ context.Context, dto credrepo.SaveCreatorCredentialDTO) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr := models.CreatorCredential{
		ID: dto.ID, CreatorID: dto.CreatorID, Name: dto.Name,
		KeyPrefix: dto.KeyPrefix, KeyHash: dto.KeyHash, CreatedAt: time.Now().UTC(),
	}
	c.creds[cr.ID] = cr
	c.credByPrefix[cr.KeyPrefix] = cr.ID
	return &cr, nil
}
func (c *memCredStore) FindByID(_ context.Context, id string) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr, ok := c.creds[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cr, nil
}
func (c *memCredStore) FindByFilter(context.Context, credrepo.CreatorCredentialFilter) (*repositories.PaginationDTO[*models.CreatorCredential], error) {
	return &repositories.PaginationDTO[*models.CreatorCredential]{}, nil
}
func (c *memCredStore) Update(context.Context, credrepo.SaveCreatorCredentialDTO) error { return nil }
func (c *memCredStore) Delete(context.Context, string) error                           { return nil }
func (c *memCredStore) FindByKeyPrefix(_ context.Context, prefix string) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id, ok := c.credByPrefix[prefix]
	if !ok {
		return nil, models.ErrNotFound
	}
	cr := c.creds[id]
	return &cr, nil
}
func (c *memCredStore) ListByCreator(_ context.Context, creatorID string) ([]models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []models.CreatorCredential
	for _, cr := range c.creds {
		if cr.CreatorID == creatorID {
			out = append(out, cr)
		}
	}
	return out, nil
}
func (c *memCredStore) Revoke(_ context.Context, creatorID, credID string, revokedAt time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr, ok := c.creds[credID]
	if !ok || (creatorID != "" && cr.CreatorID != creatorID) || cr.RevokedAt != nil {
		return models.ErrNotFound
	}
	cr.RevokedAt = &revokedAt
	c.creds[credID] = cr
	return nil
}
func (c *memCredStore) TouchLastUsed(context.Context, string, time.Time) error { return nil }

type memVUStore struct{ *memStore }

func (v *memVUStore) Save(_ context.Context, dto vurepo.SaveValueUnitDTO) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, exists := v.vuByCode[dto.Code]; exists {
		return nil, models.ErrConflict
	}
	now := time.Now().UTC()
	vu := models.ValueUnit{
		ID: dto.ID, Code: dto.Code, Name: dto.Name, Category: dto.Category,
		Symbol: dto.Symbol, Decimals: dto.Decimals, Status: dto.Status,
		CreatedAt: now, UpdatedAt: now,
	}
	v.valueUnits[vu.ID] = vu
	v.vuByCode[vu.Code] = vu.ID
	return &vu, nil
}
func (v *memVUStore) FindByID(_ context.Context, id string) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vu, ok := v.valueUnits[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &vu, nil
}
func (v *memVUStore) FindByCode(_ context.Context, code string) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	id, ok := v.vuByCode[code]
	if !ok {
		return nil, models.ErrNotFound
	}
	vu := v.valueUnits[id]
	return &vu, nil
}
func (v *memVUStore) FindByFilter(context.Context, vurepo.ValueUnitFilter) (*repositories.PaginationDTO[*models.ValueUnit], error) {
	return &repositories.PaginationDTO[*models.ValueUnit]{}, nil
}
func (v *memVUStore) Update(context.Context, vurepo.SaveValueUnitDTO) error { return nil }
func (v *memVUStore) Delete(context.Context, string) error                 { return nil }
func (v *memVUStore) UpdateStatus(_ context.Context, id string, status models.ValueUnitStatus) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vu, ok := v.valueUnits[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	vu.Status = status
	vu.UpdatedAt = time.Now().UTC()
	if status == models.ValueUnitStatusRetired && vu.RetiredAt == nil {
		now := time.Now().UTC()
		vu.RetiredAt = &now
	}
	v.valueUnits[id] = vu
	return &vu, nil
}

type memCVStore struct{ *memStore }

func (s *memCVStore) Save(_ context.Context, dto cvrepo.SaveCustomValueDTO) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.customValues {
		if existing.CreatorID == dto.CreatorID && existing.Code == dto.Code {
			return nil, models.ErrConflict
		}
	}
	now := time.Now().UTC()
	cv := models.CustomValue{
		ID: dto.ID, CreatorID: dto.CreatorID, Code: dto.Code, Name: dto.Name, Description: dto.Description,
		BackingValueUnitID: dto.BackingValueUnitID, BackingAmount: dto.BackingAmount, Status: dto.Status,
		CreatedAt: now, UpdatedAt: now,
	}
	s.customValues[cv.ID] = cv
	return &cv, nil
}
func (s *memCVStore) FindByID(_ context.Context, id string) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv, ok := s.customValues[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cv, nil
}
func (s *memCVStore) FindByFilter(context.Context, cvrepo.CustomValueFilter) (*repositories.PaginationDTO[*models.CustomValue], error) {
	return &repositories.PaginationDTO[*models.CustomValue]{}, nil
}
func (s *memCVStore) Update(_ context.Context, dto cvrepo.SaveCustomValueDTO) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv, ok := s.customValues[dto.ID]
	if !ok {
		return models.ErrNotFound
	}
	cv.Name = dto.Name
	cv.Description = dto.Description
	cv.UpdatedAt = time.Now().UTC()
	s.customValues[dto.ID] = cv
	return nil
}
func (s *memCVStore) Delete(context.Context, string) error { return nil }
func (s *memCVStore) UpdateStatus(_ context.Context, id string, status models.CustomValueStatus, reason string) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv, ok := s.customValues[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	cv.Status = status
	cv.InvalidationReason = reason
	cv.UpdatedAt = time.Now().UTC()
	if status == models.CustomValueStatusRetired && cv.RetiredAt == nil {
		now := time.Now().UTC()
		cv.RetiredAt = &now
	}
	s.customValues[id] = cv
	return &cv, nil
}

type memDomStore struct{ *memStore }

func (d *memDomStore) Save(_ context.Context, dto domrepo.SaveDomainDTO) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, existing := range d.domains {
		if existing.CustomValueID == dto.CustomValueID {
			return nil, models.ErrConflict
		}
	}
	now := time.Now().UTC()
	dom := models.Domain{
		ID: dto.ID, CreatorID: dto.CreatorID, CustomValueID: dto.CustomValueID,
		Name: dto.Name, Description: dto.Description, Status: dto.Status,
		CreatedAt: now, UpdatedAt: now,
	}
	d.domains[dom.ID] = dom
	return &dom, nil
}
func (d *memDomStore) FindByID(_ context.Context, id string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom, ok := d.domains[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &dom, nil
}
func (d *memDomStore) FindByCustomValueID(_ context.Context, cvID string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, dom := range d.domains {
		if dom.CustomValueID == cvID {
			copyDom := dom
			return &copyDom, nil
		}
	}
	return nil, models.ErrNotFound
}
func (d *memDomStore) FindByFilter(context.Context, domrepo.DomainFilter) (*repositories.PaginationDTO[*models.Domain], error) {
	return &repositories.PaginationDTO[*models.Domain]{}, nil
}
func (d *memDomStore) Update(_ context.Context, dto domrepo.SaveDomainDTO) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom, ok := d.domains[dto.ID]
	if !ok {
		return models.ErrNotFound
	}
	dom.Name = dto.Name
	dom.Description = dto.Description
	dom.UpdatedAt = time.Now().UTC()
	d.domains[dto.ID] = dom
	return nil
}
func (d *memDomStore) Delete(context.Context, string) error { return nil }
func (d *memDomStore) UpdateStatus(_ context.Context, id string, status models.DomainStatus, reason string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom, ok := d.domains[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	dom.Status = status
	dom.InvalidationReason = reason
	dom.UpdatedAt = time.Now().UTC()
	if status == models.DomainStatusRetired && dom.RetiredAt == nil {
		now := time.Now().UTC()
		dom.RetiredAt = &now
	}
	d.domains[id] = dom
	return &dom, nil
}

type memWalletStore struct{ *memStore }

func (w *memWalletStore) Save(_ context.Context, dto walletrepo.SaveWalletDTO) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, existing := range w.wallets {
		if existing.DomainID == dto.DomainID && existing.OwnerType == dto.OwnerType && existing.OwnerID == dto.OwnerID {
			return nil, models.ErrConflict
		}
	}
	now := time.Now().UTC()
	wal := models.Wallet{
		ID: dto.ID, DomainID: dto.DomainID, OwnerType: dto.OwnerType, OwnerID: dto.OwnerID,
		Status: dto.Status, CreatedAt: now, UpdatedAt: now,
	}
	w.wallets[wal.ID] = wal
	return &wal, nil
}
func (w *memWalletStore) FindByID(_ context.Context, id string) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wal, ok := w.wallets[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &wal, nil
}
func (w *memWalletStore) FindByOwner(_ context.Context, domainID string, ownerType models.WalletOwnerType, ownerID string) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, wal := range w.wallets {
		if wal.DomainID == domainID && wal.OwnerType == ownerType && wal.OwnerID == ownerID {
			copyW := wal
			return &copyW, nil
		}
	}
	return nil, models.ErrNotFound
}
func (w *memWalletStore) LockForUpdate(ctx context.Context, id string) (*models.Wallet, error) {
	return w.FindByID(ctx, id)
}
func (w *memWalletStore) FindByFilter(context.Context, walletrepo.WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
	return &repositories.PaginationDTO[*models.Wallet]{}, nil
}
func (w *memWalletStore) Update(context.Context, walletrepo.SaveWalletDTO) error { return nil }
func (w *memWalletStore) Delete(context.Context, string) error                 { return nil }
func (w *memWalletStore) UpdateStatus(_ context.Context, id string, status models.WalletStatus) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wal, ok := w.wallets[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	wal.Status = status
	wal.UpdatedAt = time.Now().UTC()
	if status == models.WalletStatusClosed && wal.ClosedAt == nil {
		now := time.Now().UTC()
		wal.ClosedAt = &now
	}
	w.wallets[id] = wal
	return &wal, nil
}
func (w *memWalletStore) GetWalletBalance(_ context.Context, walletID string) (decimal.Decimal, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.walletBal[walletID], nil
}
func (w *memWalletStore) GetDomainAggregateBalance(_ context.Context, domainID string) (decimal.Decimal, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	sum := decimal.Zero
	for _, wal := range w.wallets {
		if wal.DomainID == domainID {
			sum = sum.Add(w.walletBal[wal.ID])
		}
	}
	return sum, nil
}

type testSuite struct {
	store *memStore
	cr    *creator.Service
	vu    *value_unit.Service
	cv    *custom_value.Service
	dom   *domain.Service
	wal   *wallet.Service
}

func newTestSuite() *testSuite {
	m := newMemStore()
	auditSvc := audit.NewService(&memAuditStore{m})
	vuStore := &memVUStore{m}
	cvStore := &memCVStore{m}
	domStore := &memDomStore{m}
	walStore := &memWalletStore{m}

	return &testSuite{
		store: m,
		cr:    creator.NewService(&memCreatorStore{m}, &memCredStore{m}, m, auditSvc),
		vu:    value_unit.NewService(vuStore, m, auditSvc),
		cv:    custom_value.NewService(cvStore, vuStore, domStore, walStore, m, auditSvc),
		dom:   domain.NewService(domStore, cvStore, walStore, m, auditSvc),
		wal:   wallet.NewService(walStore, domStore, m, auditSvc),
	}
}

func TestValueUnitCreationAndLifecycle(t *testing.T) {
	ts := newTestSuite()
	ctx := context.Background()

	usd, err := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "usd", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Symbol: "$", Decimals: 2,
	})
	if err != nil {
		t.Fatalf("Create value unit: %v", err)
	}
	if usd.Code != "USD" || usd.Status != models.ValueUnitStatusActive {
		t.Fatalf("unexpected value unit: %+v", usd)
	}

	if _, err := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "USD", Name: "Dup", Category: models.ValueUnitCategoryFiat,
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate code, got %v", err)
	}

	deactivated, err := ts.vu.Deactivate(ctx, "admin", usd.ID)
	if err != nil || deactivated.Status != models.ValueUnitStatusInactive {
		t.Fatalf("Deactivate failed: %v %+v", err, deactivated)
	}
	reactivated, err := ts.vu.Activate(ctx, "admin", usd.ID)
	if err != nil || reactivated.Status != models.ValueUnitStatusActive {
		t.Fatalf("Activate failed: %v %+v", err, reactivated)
	}
	retired, err := ts.vu.Retire(ctx, "admin", usd.ID)
	if err != nil || retired.Status != models.ValueUnitStatusRetired {
		t.Fatalf("Retire failed: %v %+v", err, retired)
	}
	if _, err := ts.vu.Activate(ctx, "admin", usd.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict reactivating retired value unit, got %v", err)
	}
}

func TestCustomValueDomainAndWalletInvariants(t *testing.T) {
	ts := newTestSuite()
	ctx := context.Background()

	crA, _, _, err := ts.cr.CreateCreator(ctx, "Creator A", "key-a")
	if err != nil {
		t.Fatalf("CreateCreator A: %v", err)
	}
	crB, _, _, err := ts.cr.CreateCreator(ctx, "Creator B", "key-b")
	if err != nil {
		t.Fatalf("CreateCreator B: %v", err)
	}

	usd, err := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "USD", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Symbol: "$", Decimals: 2,
	})
	if err != nil {
		t.Fatalf("Create USD: %v", err)
	}

	// Reject zero/negative backing amount
	if _, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "BAD", Name: "Bad", BackingValueUnitID: usd.ID, BackingAmount: "0",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for 0 backing_amount, got %v", err)
	}

	cv, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "CustomCredit", Name: "Custom Credit", BackingValueUnitID: usd.ID, BackingAmount: "2.50",
	})
	if err != nil {
		t.Fatalf("Create CustomValue: %v", err)
	}
	if !cv.BackingAmount.Equal(decimal.RequireFromString("2.50")) {
		t.Fatalf("expected backing amount 2.50, got %s", cv.BackingAmount.String())
	}

	// Descriptive update preserves valuation contract
	updatedCV, err := ts.cv.Update(ctx, crA.ID, custom_value.UpdateInput{
		CustomValueID: cv.ID, Name: "Custom Credit v2", Description: "Updated desc",
	})
	if err != nil {
		t.Fatalf("Update CustomValue: %v", err)
	}
	if updatedCV.BackingValueUnitID != usd.ID || !updatedCV.BackingAmount.Equal(decimal.RequireFromString("2.50")) {
		t.Fatalf("valuation contract mutated!")
	}

	// Non-creator cannot establish domain
	if _, err := ts.dom.Create(ctx, crB.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Hijack Domain",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-creator domain creation, got %v", err)
	}

	domA, err := ts.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Domain A",
	})
	if err != nil {
		t.Fatalf("Create Domain A: %v", err)
	}

	// Exactly one domain per custom value
	if _, err := ts.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Domain A2",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for second domain on same custom value, got %v", err)
	}

	// Wallets: individual and domain owned
	indWal, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "holder-1",
	})
	if err != nil {
		t.Fatalf("Create individual wallet: %v", err)
	}
	domWal, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeDomain, OwnerID: domA.ID,
	})
	if err != nil {
		t.Fatalf("Create domain wallet: %v", err)
	}
	if indWal.OwnerType == domWal.OwnerType {
		t.Fatalf("expected distinct owner types")
	}

	// Non-zero balance blocks wallet closure, domain deactivation, domain retirement, custom value retirement
	ts.store.mu.Lock()
	ts.store.walletBal[indWal.ID] = decimal.NewFromInt(50)
	ts.store.mu.Unlock()

	if _, err := ts.wal.Close(ctx, crA.ID, indWal.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict closing non-zero wallet, got %v", err)
	}
	if _, err := ts.dom.Deactivate(ctx, crA.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict deactivating domain with non-zero balance, got %v", err)
	}
	if _, err := ts.dom.Retire(ctx, crA.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict retiring domain with non-zero balance, got %v", err)
	}
	if _, err := ts.cv.Retire(ctx, crA.ID, cv.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict retiring custom value with non-zero domain balance, got %v", err)
	}

	// Invalidating custom value atomically invalidates domain even with non-zero balance
	invCV, err := ts.cv.Invalidate(ctx, crA.ID, cv.ID, "peg broken")
	if err != nil || invCV.Status != models.CustomValueStatusInvalid {
		t.Fatalf("Invalidate failed: %v %+v", err, invCV)
	}
	domAfterInv, err := ts.dom.Get(ctx, crA.ID, domA.ID)
	if err != nil || domAfterInv.Status != models.DomainStatusInvalid {
		t.Fatalf("expected domain to be atomically invalidated, got %v %+v", err, domAfterInv)
	}

	// Cannot reactivate invalid domain directly while custom value is invalid
	if _, err := ts.dom.Reactivate(ctx, crA.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict reactivating invalid domain, got %v", err)
	}

	// Restoring validity restores both custom value and domain with original IDs
	restoredCV, err := ts.cv.RestoreValidity(ctx, crA.ID, cv.ID)
	if err != nil || restoredCV.Status != models.CustomValueStatusActive || restoredCV.ID != cv.ID {
		t.Fatalf("RestoreValidity failed: %v %+v", err, restoredCV)
	}
	domAfterRestore, err := ts.dom.Get(ctx, crA.ID, domA.ID)
	if err != nil || domAfterRestore.Status != models.DomainStatusActive || domAfterRestore.ID != domA.ID {
		t.Fatalf("expected domain to be restored with original ID, got %v %+v", err, domAfterRestore)
	}

	// Zero balance allows wallet closure (terminal) and domain retirement (without retiring custom value)
	ts.store.mu.Lock()
	ts.store.walletBal[indWal.ID] = decimal.Zero
	ts.store.mu.Unlock()

	closedWal, err := ts.wal.Close(ctx, crA.ID, indWal.ID)
	if err != nil || closedWal.Status != models.WalletStatusClosed {
		t.Fatalf("Close wallet failed: %v %+v", err, closedWal)
	}
	if _, err := ts.wal.Activate(ctx, crA.ID, indWal.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict activating closed wallet, got %v", err)
	}

	retiredDom, err := ts.dom.Retire(ctx, crA.ID, domA.ID)
	if err != nil || retiredDom.Status != models.DomainStatusRetired {
		t.Fatalf("Retire domain failed: %v %+v", err, retiredDom)
	}
	cvAfterDomRetire, err := ts.cv.Get(ctx, crA.ID, cv.ID)
	if err != nil || cvAfterDomRetire.Status != models.CustomValueStatusActive {
		t.Fatalf("expected custom value to remain active after domain retirement, got %v %+v", err, cvAfterDomRetire)
	}
}

func TestOwnershipLifecycleAndNoPartialMutation(t *testing.T) {
	ts := newTestSuite()
	ctx := context.Background()

	crA, _, _, err := ts.cr.CreateCreator(ctx, "Creator A", "key-a")
	if err != nil {
		t.Fatalf("CreateCreator A: %v", err)
	}
	crB, _, _, err := ts.cr.CreateCreator(ctx, "Creator B", "key-b")
	if err != nil {
		t.Fatalf("CreateCreator B: %v", err)
	}
	usd, err := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "USD", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Symbol: "$", Decimals: 2,
	})
	if err != nil {
		t.Fatalf("Create USD: %v", err)
	}
	cv, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "RewardPoint", Name: "Reward Point", BackingValueUnitID: usd.ID, BackingAmount: "0.50",
	})
	if err != nil {
		t.Fatalf("Create CustomValue: %v", err)
	}

	// Non-owner cannot get, update, deactivate, reactivate, invalidate, restore, or retire custom value
	if _, err := ts.cv.Get(ctx, crB.ID, cv.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Get by non-owner, got %v", err)
	}
	if _, err := ts.cv.Update(ctx, crB.ID, custom_value.UpdateInput{CustomValueID: cv.ID, Name: "X"}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Update by non-owner, got %v", err)
	}
	if _, err := ts.cv.Deactivate(ctx, crB.ID, cv.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Deactivate by non-owner, got %v", err)
	}
	if _, err := ts.cv.Invalidate(ctx, crB.ID, cv.ID, "hijack"); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Invalidate by non-owner, got %v", err)
	}
	if _, err := ts.cv.Retire(ctx, crB.ID, cv.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Retire by non-owner, got %v", err)
	}

	// CustomValue voluntary deactivate -> reactivate
	deactCV, err := ts.cv.Deactivate(ctx, crA.ID, cv.ID)
	if err != nil || deactCV.Status != models.CustomValueStatusInactive {
		t.Fatalf("Deactivate CV failed: %v %+v", err, deactCV)
	}
	reactCV, err := ts.cv.Reactivate(ctx, crA.ID, cv.ID)
	if err != nil || reactCV.Status != models.CustomValueStatusActive {
		t.Fatalf("Reactivate CV failed: %v %+v", err, reactCV)
	}

	domA, err := ts.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Domain A",
	})
	if err != nil {
		t.Fatalf("Create Domain A: %v", err)
	}

	// Non-owner cannot get, update, deactivate, reactivate, or retire domain
	if _, err := ts.dom.Get(ctx, crB.ID, domA.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Domain Get by non-owner, got %v", err)
	}
	if _, err := ts.dom.Update(ctx, crB.ID, domain.UpdateInput{DomainID: domA.ID, Name: "X"}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Domain Update by non-owner, got %v", err)
	}
	if _, err := ts.dom.Deactivate(ctx, crB.ID, domA.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Domain Deactivate by non-owner, got %v", err)
	}
	if _, err := ts.dom.Retire(ctx, crB.ID, domA.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Domain Retire by non-owner, got %v", err)
	}

	// Domain voluntary deactivate (zero balance) -> reactivate
	deactDom, err := ts.dom.Deactivate(ctx, crA.ID, domA.ID)
	if err != nil || deactDom.Status != models.DomainStatusInactive {
		t.Fatalf("Deactivate Domain failed: %v %+v", err, deactDom)
	}

	// Wallet creation in inactive domain must be rejected
	if _, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "h-1",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict creating wallet in inactive domain, got %v", err)
	}

	reactDom, err := ts.dom.Reactivate(ctx, crA.ID, domA.ID)
	if err != nil || reactDom.Status != models.DomainStatusActive {
		t.Fatalf("Reactivate Domain failed: %v %+v", err, reactDom)
	}

	// Wallet creation, duplicate rejection, non-owner rejection, deactivate/activate
	w1, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "h-1",
	})
	if err != nil {
		t.Fatalf("Create wallet: %v", err)
	}
	if _, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "h-1",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate wallet, got %v", err)
	}
	if _, err := ts.wal.Create(ctx, crB.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "h-2",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on wallet create by non-owner, got %v", err)
	}
	if _, err := ts.wal.Close(ctx, crB.ID, w1.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on wallet close by non-owner, got %v", err)
	}

	deactW, err := ts.wal.Deactivate(ctx, crA.ID, w1.ID)
	if err != nil || deactW.Status != models.WalletStatusInactive {
		t.Fatalf("Deactivate wallet failed: %v %+v", err, deactW)
	}
	actW, err := ts.wal.Activate(ctx, crA.ID, w1.ID)
	if err != nil || actW.Status != models.WalletStatusActive {
		t.Fatalf("Activate wallet failed: %v %+v", err, actW)
	}

	// Verify rejected operations do not partially mutate state
	ts.store.mu.Lock()
	ts.store.walletBal[w1.ID] = decimal.NewFromInt(10)
	ts.store.mu.Unlock()

	if _, err := ts.wal.Close(ctx, crA.ID, w1.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict closing non-zero wallet, got %v", err)
	}
	if wAfter, _ := ts.wal.Get(ctx, crA.ID, w1.ID); wAfter.Status != models.WalletStatusActive {
		t.Fatalf("wallet status mutated after rejected close: %s", wAfter.Status)
	}
	if _, err := ts.dom.Deactivate(ctx, crA.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict deactivating non-zero domain, got %v", err)
	}
	if dAfter, _ := ts.dom.Get(ctx, crA.ID, domA.ID); dAfter.Status != models.DomainStatusActive {
		t.Fatalf("domain status mutated after rejected deactivate: %s", dAfter.Status)
	}
	if _, err := ts.cv.Retire(ctx, crA.ID, cv.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict retiring non-zero custom value, got %v", err)
	}
	if cvAfter, _ := ts.cv.Get(ctx, crA.ID, cv.ID); cvAfter.Status != models.CustomValueStatusActive {
		t.Fatalf("custom value status mutated after rejected retire: %s", cvAfter.Status)
	}

	// Clear balance, retire domain, verify terminal state
	ts.store.mu.Lock()
	ts.store.walletBal[w1.ID] = decimal.Zero
	ts.store.mu.Unlock()

	if _, err := ts.dom.Retire(ctx, crA.ID, domA.ID); err != nil {
		t.Fatalf("Retire domain: %v", err)
	}
	if _, err := ts.dom.Reactivate(ctx, crA.ID, domA.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict reactivating retired domain, got %v", err)
	}
	if _, err := ts.dom.Update(ctx, crA.ID, domain.UpdateInput{DomainID: domA.ID, Name: "New"}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict updating retired domain, got %v", err)
	}
}
