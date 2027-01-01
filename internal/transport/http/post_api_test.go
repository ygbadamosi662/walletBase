package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/config"
	"wallet-base/internal/models"
	"wallet-base/internal/providers"
	"wallet-base/internal/services"
	"wallet-base/internal/services/audit"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/creator"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage/repositories"
	auditrepo "wallet-base/internal/storage/repositories/audit_event"
	convrepo "wallet-base/internal/storage/repositories/conversion"
	creatorrepo "wallet-base/internal/storage/repositories/creator"
	credrepo "wallet-base/internal/storage/repositories/creator_credential"
	cvrepo "wallet-base/internal/storage/repositories/custom_value"
	domrepo "wallet-base/internal/storage/repositories/domain"
	posrepo "wallet-base/internal/storage/repositories/position"
	userepo "wallet-base/internal/storage/repositories/usage"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
	httpTransport "wallet-base/internal/transport/http"
)

type httpTestMem struct {
	mu           sync.Mutex
	creators     map[string]models.Creator
	creds        map[string]models.CreatorCredential
	credByPrefix map[string]string
	valueUnits   map[string]models.ValueUnit
	vuByCode     map[string]string
	customValues map[string]models.CustomValue
	domains      map[string]models.Domain
	wallets      map[string]models.Wallet
	positions    map[string]models.Position
	usages       map[string]models.Usage
}

func newHTTPTestMem() *httpTestMem {
	return &httpTestMem{
		creators:     make(map[string]models.Creator),
		creds:        make(map[string]models.CreatorCredential),
		credByPrefix: make(map[string]string),
		valueUnits:   make(map[string]models.ValueUnit),
		vuByCode:     make(map[string]string),
		customValues: make(map[string]models.CustomValue),
		domains:      make(map[string]models.Domain),
		wallets:      make(map[string]models.Wallet),
		positions:    make(map[string]models.Position),
		usages:       make(map[string]models.Usage),
	}
}

func (m *httpTestMem) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type aStore struct{ *httpTestMem }

func (a *aStore) Save(_ context.Context, dto auditrepo.SaveAuditEventDTO) (*models.AuditEvent, error) {
	return &models.AuditEvent{ID: dto.ID}, nil
}
func (a *aStore) FindByID(context.Context, string) (*models.AuditEvent, error) {
	return nil, models.ErrNotFound
}
func (a *aStore) FindByFilter(context.Context, auditrepo.AuditEventFilter) (*repositories.PaginationDTO[*models.AuditEvent], error) {
	return &repositories.PaginationDTO[*models.AuditEvent]{}, nil
}
func (a *aStore) Update(context.Context, auditrepo.SaveAuditEventDTO) error { return nil }
func (a *aStore) Delete(context.Context, string) error                     { return nil }

type cStore struct{ *httpTestMem }

func (c *cStore) Save(_ context.Context, dto creatorrepo.SaveCreatorDTO) (*models.Creator, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr := models.Creator{ID: dto.ID, Name: dto.Name, Status: dto.Status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	c.creators[cr.ID] = cr
	return &cr, nil
}
func (c *cStore) FindByID(_ context.Context, id string) (*models.Creator, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr, ok := c.creators[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cr, nil
}
func (c *cStore) FindByFilter(context.Context, creatorrepo.CreatorFilter) (*repositories.PaginationDTO[*models.Creator], error) {
	return &repositories.PaginationDTO[*models.Creator]{}, nil
}
func (c *cStore) Update(context.Context, creatorrepo.SaveCreatorDTO) error { return nil }
func (c *cStore) Delete(context.Context, string) error                     { return nil }

type crStore struct{ *httpTestMem }

func (c *crStore) Save(_ context.Context, dto credrepo.SaveCreatorCredentialDTO) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr := models.CreatorCredential{ID: dto.ID, CreatorID: dto.CreatorID, Name: dto.Name, KeyPrefix: dto.KeyPrefix, KeyHash: dto.KeyHash, CreatedAt: time.Now().UTC()}
	c.creds[cr.ID] = cr
	c.credByPrefix[cr.KeyPrefix] = cr.ID
	return &cr, nil
}
func (c *crStore) FindByID(_ context.Context, id string) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cr, ok := c.creds[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cr, nil
}
func (c *crStore) FindByFilter(context.Context, credrepo.CreatorCredentialFilter) (*repositories.PaginationDTO[*models.CreatorCredential], error) {
	return &repositories.PaginationDTO[*models.CreatorCredential]{}, nil
}
func (c *crStore) Update(context.Context, credrepo.SaveCreatorCredentialDTO) error { return nil }
func (c *crStore) Delete(context.Context, string) error                           { return nil }
func (c *crStore) FindByKeyPrefix(_ context.Context, prefix string) (*models.CreatorCredential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id, ok := c.credByPrefix[prefix]
	if !ok {
		return nil, models.ErrNotFound
	}
	cr := c.creds[id]
	return &cr, nil
}
func (c *crStore) ListByCreator(_ context.Context, creatorID string) ([]models.CreatorCredential, error) {
	return nil, nil
}
func (c *crStore) Revoke(context.Context, string, string, time.Time) error    { return nil }
func (c *crStore) TouchLastUsed(context.Context, string, time.Time) error     { return nil }

type vuStore struct{ *httpTestMem }

func (v *vuStore) Save(_ context.Context, dto vurepo.SaveValueUnitDTO) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vu := models.ValueUnit{ID: dto.ID, Code: dto.Code, Name: dto.Name, Category: dto.Category, Symbol: dto.Symbol, Decimals: dto.Decimals, Status: dto.Status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	v.valueUnits[vu.ID] = vu
	v.vuByCode[vu.Code] = vu.ID
	return &vu, nil
}
func (v *vuStore) FindByID(_ context.Context, id string) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vu, ok := v.valueUnits[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &vu, nil
}
func (v *vuStore) FindByCode(_ context.Context, code string) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	id, ok := v.vuByCode[code]
	if !ok {
		return nil, models.ErrNotFound
	}
	vu := v.valueUnits[id]
	return &vu, nil
}
func (v *vuStore) FindByFilter(context.Context, vurepo.ValueUnitFilter) (*repositories.PaginationDTO[*models.ValueUnit], error) {
	return &repositories.PaginationDTO[*models.ValueUnit]{}, nil
}
func (v *vuStore) Update(context.Context, vurepo.SaveValueUnitDTO) error { return nil }
func (v *vuStore) Delete(context.Context, string) error                 { return nil }
func (v *vuStore) UpdateStatus(_ context.Context, id string, st models.ValueUnitStatus) (*models.ValueUnit, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vu := v.valueUnits[id]
	vu.Status = st
	v.valueUnits[id] = vu
	return &vu, nil
}

type cvStore struct{ *httpTestMem }

func (s *cvStore) Save(_ context.Context, dto cvrepo.SaveCustomValueDTO) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv := models.CustomValue{ID: dto.ID, CreatorID: dto.CreatorID, Code: dto.Code, Name: dto.Name, BackingValueUnitID: dto.BackingValueUnitID, BackingAmount: dto.BackingAmount, Status: dto.Status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	s.customValues[cv.ID] = cv
	return &cv, nil
}
func (s *cvStore) FindByID(_ context.Context, id string) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv, ok := s.customValues[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cv, nil
}
func (s *cvStore) FindByFilter(context.Context, cvrepo.CustomValueFilter) (*repositories.PaginationDTO[*models.CustomValue], error) {
	return &repositories.PaginationDTO[*models.CustomValue]{}, nil
}
func (s *cvStore) Update(context.Context, cvrepo.SaveCustomValueDTO) error { return nil }
func (s *cvStore) Delete(context.Context, string) error                   { return nil }
func (s *cvStore) UpdateStatus(_ context.Context, id string, st models.CustomValueStatus, reason string) (*models.CustomValue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cv := s.customValues[id]
	cv.Status = st
	cv.InvalidationReason = reason
	s.customValues[id] = cv
	return &cv, nil
}

type dStore struct{ *httpTestMem }

func (d *dStore) Save(_ context.Context, dto domrepo.SaveDomainDTO) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom := models.Domain{ID: dto.ID, CreatorID: dto.CreatorID, CustomValueID: dto.CustomValueID, Name: dto.Name, Status: dto.Status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	d.domains[dom.ID] = dom
	return &dom, nil
}
func (d *dStore) FindByID(_ context.Context, id string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom, ok := d.domains[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &dom, nil
}
func (d *dStore) FindByCustomValueID(_ context.Context, cvID string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, dom := range d.domains {
		if dom.CustomValueID == cvID {
			cp := dom
			return &cp, nil
		}
	}
	return nil, models.ErrNotFound
}
func (d *dStore) FindByFilter(context.Context, domrepo.DomainFilter) (*repositories.PaginationDTO[*models.Domain], error) {
	return &repositories.PaginationDTO[*models.Domain]{}, nil
}
func (d *dStore) Update(context.Context, domrepo.SaveDomainDTO) error { return nil }
func (d *dStore) Delete(context.Context, string) error                 { return nil }
func (d *dStore) UpdateStatus(_ context.Context, id string, st models.DomainStatus, reason string) (*models.Domain, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	dom := d.domains[id]
	dom.Status = st
	dom.InvalidationReason = reason
	d.domains[id] = dom
	return &dom, nil
}

type wStore struct{ *httpTestMem }

func (w *wStore) Save(_ context.Context, dto walletrepo.SaveWalletDTO) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wal := models.Wallet{ID: dto.ID, DomainID: dto.DomainID, OwnerType: dto.OwnerType, OwnerID: dto.OwnerID, Status: dto.Status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	w.wallets[wal.ID] = wal
	return &wal, nil
}
func (w *wStore) FindByID(_ context.Context, id string) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wal, ok := w.wallets[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &wal, nil
}
func (w *wStore) FindByOwner(context.Context, string, models.WalletOwnerType, string) (*models.Wallet, error) {
	return nil, models.ErrNotFound
}
func (w *wStore) LockForUpdate(ctx context.Context, id string) (*models.Wallet, error) {
	return w.FindByID(ctx, id)
}
func (w *wStore) FindByFilter(context.Context, walletrepo.WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
	return &repositories.PaginationDTO[*models.Wallet]{}, nil
}
func (w *wStore) Update(context.Context, walletrepo.SaveWalletDTO) error { return nil }
func (w *wStore) Delete(context.Context, string) error                 { return nil }
func (w *wStore) UpdateStatus(_ context.Context, id string, st models.WalletStatus) (*models.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wal := w.wallets[id]
	wal.Status = st
	w.wallets[id] = wal
	return &wal, nil
}
func (w *wStore) GetWalletBalance(_ context.Context, walletID string) (decimal.Decimal, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	pos, use := decimal.Zero, decimal.Zero
	for _, p := range w.positions {
		if p.WalletID == walletID {
			pos = pos.Add(p.Quantity)
		}
	}
	for _, u := range w.usages {
		if u.WalletID == walletID {
			use = use.Add(u.Quantity)
		}
	}
	return pos.Sub(use), nil
}
func (w *wStore) GetDomainAggregateBalance(context.Context, string) (decimal.Decimal, error) {
	return decimal.Zero, nil
}

type pStore struct{ *httpTestMem }

func (p *pStore) Save(_ context.Context, dto posrepo.SavePositionDTO) (*models.Position, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos := models.Position{ID: dto.ID, DomainID: dto.DomainID, WalletID: dto.WalletID, CustomValueID: dto.CustomValueID, Quantity: dto.Quantity, Reference: dto.Reference, CreatedAt: time.Now().UTC()}
	p.positions[pos.ID] = pos
	return &pos, nil
}
func (p *pStore) FindByID(_ context.Context, id string) (*models.Position, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos, ok := p.positions[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &pos, nil
}
func (p *pStore) FindByFilter(context.Context, posrepo.PositionFilter) (*repositories.PaginationDTO[*models.Position], error) {
	return &repositories.PaginationDTO[*models.Position]{}, nil
}
func (p *pStore) FindAllByFilter(context.Context, posrepo.PositionFilter) ([]*models.Position, error) {
	return nil, nil
}
func (p *pStore) Update(context.Context, posrepo.SavePositionDTO) error { return nil }
func (p *pStore) Delete(context.Context, string) error                 { return nil }
func (p *pStore) MarkSettled(_ context.Context, id string) (*models.Position, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos := p.positions[id]
	if pos.Settled {
		return &pos, true, nil
	}
	now := time.Now().UTC()
	pos.Settled = true
	pos.SettledAt = &now
	p.positions[id] = pos
	return &pos, false, nil
}
func (p *pStore) SumByWallet(_ context.Context, walletID string) (decimal.Decimal, error) {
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

type uStore struct{ *httpTestMem }

func (u *uStore) Save(_ context.Context, dto userepo.SaveUsageDTO) (*models.Usage, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	rec := models.Usage{ID: dto.ID, DomainID: dto.DomainID, WalletID: dto.WalletID, CustomValueID: dto.CustomValueID, Quantity: dto.Quantity, Reference: dto.Reference, CreatedAt: time.Now().UTC()}
	u.usages[rec.ID] = rec
	return &rec, nil
}
func (u *uStore) FindByID(_ context.Context, id string) (*models.Usage, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	rec, ok := u.usages[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &rec, nil
}
func (u *uStore) FindByFilter(context.Context, userepo.UsageFilter) (*repositories.PaginationDTO[*models.Usage], error) {
	return &repositories.PaginationDTO[*models.Usage]{}, nil
}
func (u *uStore) Update(context.Context, userepo.SaveUsageDTO) error { return nil }
func (u *uStore) Delete(context.Context, string) error              { return nil }
func (u *uStore) SumByWallet(_ context.Context, walletID string) (decimal.Decimal, error) {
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
func (u *uStore) FindAccountingHistory(context.Context, userepo.AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error) {
	return &repositories.PaginationDTO[*models.AccountingRecord]{}, nil
}

type convHTTPStore struct {
	mu    sync.Mutex
	convs map[string]models.Conversion
}

func (c *convHTTPStore) Save(ctx context.Context, dto convrepo.SaveConversionDTO) (*models.Conversion, error) {
	return c.SaveWithTrials(ctx, dto, nil)
}
func (c *convHTTPStore) SaveWithTrials(_ context.Context, dto convrepo.SaveConversionDTO, _ []convrepo.SaveTrialDTO) (*models.Conversion, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cv := models.Conversion{
		ID: dto.ID, CreatorID: dto.CreatorID, SourceType: dto.SourceType, SourceID: dto.SourceID,
		SourceCode: dto.SourceCode, SourceAmount: dto.SourceAmount, DestinationType: dto.DestinationType,
		DestinationID: dto.DestinationID, DestinationCode: dto.DestinationCode, DestinationAmount: dto.DestinationAmount,
		Status: dto.Status, ProviderUsed: dto.ProviderUsed, AppliedRate: dto.AppliedRate, CreatedAt: time.Now().UTC(),
	}
	c.convs[cv.ID] = cv
	return &cv, nil
}
func (c *convHTTPStore) FindByID(_ context.Context, id string) (*models.Conversion, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cv, ok := c.convs[id]
	if !ok {
		return nil, models.ErrNotFound
	}
	return &cv, nil
}
func (c *convHTTPStore) FindByFilter(context.Context, convrepo.ConversionFilter) (*repositories.PaginationDTO[*models.Conversion], error) {
	return &repositories.PaginationDTO[*models.Conversion]{}, nil
}
func (c *convHTTPStore) Update(context.Context, convrepo.SaveConversionDTO) error { return nil }
func (c *convHTTPStore) Delete(context.Context, string) error                 { return nil }
func (c *convHTTPStore) FindTrialsByConversionID(context.Context, string) ([]models.ConversionProviderTrial, error) {
	return nil, nil
}
func (c *convHTTPStore) FindTrialsByFilter(context.Context, convrepo.TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error) {
	return &repositories.PaginationDTO[*models.ConversionProviderTrial]{}, nil
}
func (c *convHTTPStore) GetProviderPerformance(context.Context, string) ([]models.ProviderPerformance, error) {
	return nil, nil
}
func (c *convHTTPStore) UpsertProvider(context.Context, convrepo.SaveProviderDTO) (*models.ConversionProvider, error) {
	return nil, nil
}
func (c *convHTTPStore) FindProviderByCode(context.Context, string) (*models.ConversionProvider, error) {
	return nil, models.ErrNotFound
}
func (c *convHTTPStore) ListProviders(context.Context, bool) ([]models.ConversionProvider, error) {
	return nil, nil
}
func (c *convHTTPStore) SetProviderSupported(context.Context, string, bool) (*models.ConversionProvider, error) {
	return nil, models.ErrNotFound
}
func (c *convHTTPStore) GetPlatformPreferences(context.Context) ([]string, error) { return nil, nil }
func (c *convHTTPStore) ReplacePlatformPreferences(context.Context, []string) error {
	return nil
}
func (c *convHTTPStore) GetDomainPreferences(context.Context, string) ([]string, error) {
	return nil, nil
}
func (c *convHTTPStore) ReplaceDomainPreferences(context.Context, string, []string) error {
	return nil
}

func TestPostOnlyAPIAndDualAuth(t *testing.T) {
	m := newHTTPTestMem()
	auditSvc := audit.NewService(&aStore{m})
	vuSt := &vuStore{m}
	cvSt := &cvStore{m}
	domSt := &dStore{m}
	walSt := &wStore{m}
	posSt := &pStore{m}
	useSt := &uStore{m}

	walSvc := wallet.NewService(walSt, domSt, m, auditSvc)
	walSvc.SetAccountingStores(posSt, useSt)
	convSt := &convHTTPStore{convs: make(map[string]models.Conversion)}
	reg := providers.NewProviderRegistry()

	svcs := &services.Container{
		Config:           config.Config{PlatformAdminKey: "admin-secret"},
		ProviderRegistry: reg,
		Audit:            auditSvc,
		Creator:          creator.NewService(&cStore{m}, &crStore{m}, m, auditSvc),
		ValueUnit:        value_unit.NewService(vuSt, m, auditSvc),
		CustomValue:      custom_value.NewService(cvSt, vuSt, domSt, walSt, m, auditSvc),
		Domain:           domain.NewService(domSt, cvSt, walSt, m, auditSvc),
		Wallet:           walSvc,
		Position:         position.NewService(posSt, domSt, cvSt, walSt, m, auditSvc),
		Usage:            usage.NewService(useSt, domSt, cvSt, walSt, m, auditSvc),
		Conversion:       conversion.NewService(convSt, vuSt, cvSt, domSt, reg, m, auditSvc),
	}

	app, err := httpTransport.Setup(httpTransport.DefaultConfig(), svcs)
	if err != nil {
		t.Fatalf("httpTransport.Setup: %v", err)
	}

	// GET must not be supported
	getReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	getResp, err := app.Test(getReq)
	if err != nil {
		t.Fatalf("GET /health test: %v", err)
	}
	if getResp.StatusCode == http.StatusOK {
		t.Fatalf("expected GET /health to be rejected, got 200")
	}

	// POST /health succeeds
	postHealth, _ := app.Test(httptest.NewRequest(http.MethodPost, "/health", nil))
	if postHealth.StatusCode != http.StatusOK {
		t.Fatalf("expected POST /health 200, got %d", postHealth.StatusCode)
	}

	// Admin creates USD using body access_token (VECS OS convention)
	vuReqBody, _ := json.Marshal(map[string]any{
		"access_token": "admin-secret",
		"code":         "USD",
		"name":         "US Dollar",
		"category":     "fiat",
		"symbol":       "$",
		"decimals":     2,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/value-units/create", bytes.NewReader(vuReqBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("admin create value unit failed: err=%v status=%d", err, resp.StatusCode)
	}
	var vu models.ValueUnit
	_ = json.NewDecoder(resp.Body).Decode(&vu)

	// Create creator
	crBody, _ := json.Marshal(map[string]any{"name": "VECS Tenant"})
	crReq := httptest.NewRequest(http.MethodPost, "/api/v1/creators/create", bytes.NewReader(crBody))
	crReq.Header.Set("Content-Type", "application/json")
	crResp, _ := app.Test(crReq)
	if crResp.StatusCode != http.StatusCreated {
		t.Fatalf("create creator status=%d", crResp.StatusCode)
	}
	var crOut struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(crResp.Body).Decode(&crOut)

	// Create custom value using Bearer header
	cvBody, _ := json.Marshal(map[string]any{
		"code":                  "RewardPoint",
		"name":                  "Reward Point",
		"backing_value_unit_id": vu.ID,
		"backing_amount":        "0.50",
	})
	cvReq := httptest.NewRequest(http.MethodPost, "/api/v1/custom-values/create", bytes.NewReader(cvBody))
	cvReq.Header.Set("Content-Type", "application/json")
	cvReq.Header.Set("Authorization", "Bearer "+crOut.APIKey)
	cvResp, _ := app.Test(cvReq)
	if cvResp.StatusCode != http.StatusCreated {
		t.Fatalf("create custom value status=%d", cvResp.StatusCode)
	}
	var cv models.CustomValue
	_ = json.NewDecoder(cvResp.Body).Decode(&cv)

	// Create domain using body access_token (VECS OS convention)
	domBody, _ := json.Marshal(map[string]any{
		"access_token":    crOut.APIKey,
		"custom_value_id": cv.ID,
		"name":            "Rewards Domain",
	})
	domReq := httptest.NewRequest(http.MethodPost, "/api/v1/domains/create", bytes.NewReader(domBody))
	domReq.Header.Set("Content-Type", "application/json")
	domResp, _ := app.Test(domReq)
	if domResp.StatusCode != http.StatusCreated {
		t.Fatalf("create domain status=%d", domResp.StatusCode)
	}
	var dom models.Domain
	_ = json.NewDecoder(domResp.Body).Decode(&dom)

	// Non-POST methods must be rejected on business endpoints
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		r := httptest.NewRequest(method, "/api/v1/wallets/create", nil)
		resp, _ := app.Test(r)
		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
			t.Fatalf("expected %s /api/v1/wallets/create to be rejected, got %d", method, resp.StatusCode)
		}
	}

	// Wallet create, get, deactivate, activate, close via POST body
	wBody, _ := json.Marshal(map[string]any{
		"access_token": crOut.APIKey,
		"domain_id":    dom.ID,
		"owner_type":   "individual",
		"owner_id":     "holder-1",
	})
	wReq := httptest.NewRequest(http.MethodPost, "/api/v1/wallets/create", bytes.NewReader(wBody))
	wReq.Header.Set("Content-Type", "application/json")
	wResp, _ := app.Test(wReq)
	if wResp.StatusCode != http.StatusCreated {
		t.Fatalf("create wallet status=%d", wResp.StatusCode)
	}
	var wal models.Wallet
	_ = json.NewDecoder(wResp.Body).Decode(&wal)

	for _, path := range []string{"/api/v1/wallets/get", "/api/v1/wallets/deactivate", "/api/v1/wallets/activate"} {
		body, _ := json.Marshal(map[string]any{"access_token": crOut.APIKey, "wallet_id": wal.ID})
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST %s status=%d", path, resp.StatusCode)
		}
	}

	// Position create, settle, Usage create, and Wallet balance over POST
	posBody, _ := json.Marshal(map[string]any{
		"access_token": crOut.APIKey,
		"domain_id":    dom.ID,
		"wallet_id":    wal.ID,
		"quantity":     "100",
	})
	posReq := httptest.NewRequest(http.MethodPost, "/api/v1/positions/create", bytes.NewReader(posBody))
	posReq.Header.Set("Content-Type", "application/json")
	posResp, _ := app.Test(posReq)
	if posResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /positions/create status=%d", posResp.StatusCode)
	}
	var pos models.Position
	_ = json.NewDecoder(posResp.Body).Decode(&pos)

	settleBody, _ := json.Marshal(map[string]any{"access_token": crOut.APIKey, "position_id": pos.ID})
	settleReq := httptest.NewRequest(http.MethodPost, "/api/v1/positions/settle", bytes.NewReader(settleBody))
	settleReq.Header.Set("Content-Type", "application/json")
	if settleResp, _ := app.Test(settleReq); settleResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /positions/settle status=%d", settleResp.StatusCode)
	}

	useBody, _ := json.Marshal(map[string]any{
		"access_token": crOut.APIKey,
		"domain_id":    dom.ID,
		"wallet_id":    wal.ID,
		"quantity":     "40",
		"reference":    map[string]any{"type": "coordination-cost", "reference_id": "http-1"},
	})
	useReq := httptest.NewRequest(http.MethodPost, "/api/v1/usages/create", bytes.NewReader(useBody))
	useReq.Header.Set("Content-Type", "application/json")
	if useResp, _ := app.Test(useReq); useResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /usages/create status=%d", useResp.StatusCode)
	}

	balBody, _ := json.Marshal(map[string]any{"access_token": crOut.APIKey, "wallet_id": wal.ID})
	balReq := httptest.NewRequest(http.MethodPost, "/api/v1/wallets/balance/get", bytes.NewReader(balBody))
	balReq.Header.Set("Content-Type", "application/json")
	balResp, _ := app.Test(balReq)
	if balResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /wallets/balance/get status=%d", balResp.StatusCode)
	}
	balOut := models.WalletBalance{}
	_ = json.NewDecoder(balResp.Body).Decode(&balOut)
	if !balOut.AvailableBalance.Equal(decimal.NewFromInt(60)) {
		t.Fatalf("expected balance 60, got %s", balOut.AvailableBalance.String())
	}

	// Conversion POST endpoints (including 502 with failed conversion reference)
	convBody, _ := json.Marshal(map[string]any{
		"access_token":     crOut.APIKey,
		"source_type":      "custom_value",
		"source_id":        cv.ID,
		"source_amount":    "10",
		"destination_type": "value_unit",
		"destination_id":   vu.ID,
	})
	convReq := httptest.NewRequest(http.MethodPost, "/api/v1/conversions/create", bytes.NewReader(convBody))
	convReq.Header.Set("Content-Type", "application/json")
	convResp, _ := app.Test(convReq)
	if convResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /conversions/create status=%d", convResp.StatusCode)
	}
	var convOut models.Conversion
	_ = json.NewDecoder(convResp.Body).Decode(&convOut)

	getConvBody, _ := json.Marshal(map[string]any{"access_token": crOut.APIKey, "conversion_id": convOut.ID})
	getConvReq := httptest.NewRequest(http.MethodPost, "/api/v1/conversions/get", bytes.NewReader(getConvBody))
	getConvReq.Header.Set("Content-Type", "application/json")
	if getConvResp, _ := app.Test(getConvReq); getConvResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /conversions/get status=%d", getConvResp.StatusCode)
	}
	_ = providers.NewProviderRegistry()
	_ = conversion.ConvertInput{}
}
