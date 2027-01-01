package services_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"

	"wallet-base/internal/config"
	"wallet-base/internal/models"
	"wallet-base/internal/providers"
	"wallet-base/internal/services"
	"wallet-base/internal/services/barter_exchange"
	"wallet-base/internal/services/conversion"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/localization"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/wallet"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/dbs"
	barterrepo "wallet-base/internal/storage/repositories/barter_exchange"
	userepo "wallet-base/internal/storage/repositories/usage"
)

func TestLivePostgresWalletBaseFoundation(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{
		Active:   storage.DriverPostgres,
		Postgres: pool,
	}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: "live-admin"})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	// 1. Verify seeded USD value unit exists
	usd, err := svcs.ValueUnit.GetByCode(ctx, "USD")
	if err != nil {
		t.Fatalf("GetByCode USD: %v", err)
	}

	// 2. Creator creation and API key validation
	crA, _, keyA, err := svcs.Creator.CreateCreator(ctx, "Live Creator A", "default")
	if err != nil {
		t.Fatalf("CreateCreator A: %v", err)
	}
	crB, _, _, err := svcs.Creator.CreateCreator(ctx, "Live Creator B", "default")
	if err != nil {
		t.Fatalf("CreateCreator B: %v", err)
	}
	if _, _, err := svcs.Creator.ValidateAPIKey(ctx, keyA); err != nil {
		t.Fatalf("ValidateAPIKey A: %v", err)
	}

	// 3. Custom value creation + DB-level contract immutability trigger
	cv, err := svcs.CustomValue.Create(ctx, crA.ID, custom_value.CreateInput{
		Code:               "LiveCredit_" + crA.ID[:8],
		Name:               "Live Credit",
		BackingValueUnitID: usd.ID,
		BackingAmount:      "2.00",
	})
	if err != nil {
		t.Fatalf("Create CustomValue: %v", err)
	}

	if _, execErr := pool.Exec(ctx, `UPDATE custom_values SET backing_amount = 99 WHERE id = $1`, cv.ID); execErr == nil {
		t.Fatalf("expected DB trigger to reject backing_amount mutation")
	}

	// 4. Domain creation: non-creator rejected, one-domain-per-custom-value enforced
	if _, err := svcs.Domain.Create(ctx, crB.ID, domain.CreateInput{
		CustomValueID: cv.ID,
		Name:          "Hijack",
	}); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}

	domA, err := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID,
		Name:          "Live Domain A",
	})
	if err != nil {
		t.Fatalf("Create Domain A: %v", err)
	}
	if _, err := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID,
		Name:          "Duplicate Domain",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate domain, got %v", err)
	}

	// 5. Atomic invalidation & restoration
	if _, err := svcs.CustomValue.Invalidate(ctx, crA.ID, cv.ID, "peg broken"); err != nil {
		t.Fatalf("Invalidate CustomValue: %v", err)
	}
	domCheck, err := svcs.Domain.Get(ctx, crA.ID, domA.ID)
	if err != nil || domCheck.Status != models.DomainStatusInvalid {
		t.Fatalf("expected domain to be invalid, got %v %+v", err, domCheck)
	}
	if _, err := svcs.CustomValue.RestoreValidity(ctx, crA.ID, cv.ID); err != nil {
		t.Fatalf("RestoreValidity: %v", err)
	}

	// 6. Individual and domain-owned wallets
	wInd, err := svcs.Wallet.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "member-1",
	})
	if err != nil {
		t.Fatalf("Create individual wallet: %v", err)
	}
	if _, err := svcs.Wallet.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeDomain, OwnerID: domA.ID,
	}); err != nil {
		t.Fatalf("Create domain wallet: %v", err)
	}
	if _, err := svcs.Wallet.Close(ctx, crA.ID, wInd.ID); err != nil {
		t.Fatalf("Close wallet: %v", err)
	}
}

func TestLivePostgresPositionAndUsage(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: "live-admin"})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, err := svcs.ValueUnit.GetByCode(ctx, "USD")
	if err != nil {
		t.Fatalf("GetByCode USD: %v", err)
	}
	cr, _, _, err := svcs.Creator.CreateCreator(ctx, "Live PosUse Creator", "default")
	if err != nil {
		t.Fatalf("CreateCreator: %v", err)
	}
	cv, err := svcs.CustomValue.Create(ctx, cr.ID, custom_value.CreateInput{
		Code: "LivePos_" + cr.ID[:8], Name: "Live Pos", BackingValueUnitID: usd.ID, BackingAmount: "1.00",
	})
	if err != nil {
		t.Fatalf("Create CustomValue: %v", err)
	}
	dom, err := svcs.Domain.Create(ctx, cr.ID, domain.CreateInput{CustomValueID: cv.ID, Name: "Live Pos Domain"})
	if err != nil {
		t.Fatalf("Create Domain: %v", err)
	}
	wal, err := svcs.Wallet.Create(ctx, cr.ID, wallet.CreateInput{
		DomainID: dom.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "holder-live-1",
	})
	if err != nil {
		t.Fatalf("Create Wallet: %v", err)
	}

	// Issue two Positions: 100 and 50
	p1, err := svcs.Position.Create(ctx, cr.ID, position.CreateInput{
		DomainID: dom.ID, WalletID: wal.ID, Quantity: "100",
		Reference: &models.TypedReference{Type: "localized-integration", ReferenceID: "loc-live-1"},
	})
	if err != nil {
		t.Fatalf("Create Position 1: %v", err)
	}
	p2, err := svcs.Position.Create(ctx, cr.ID, position.CreateInput{
		DomainID: dom.ID, WalletID: wal.ID, Quantity: "50",
	})
	if err != nil {
		t.Fatalf("Create Position 2: %v", err)
	}

	// DB trigger blocks Position quantity mutation and reverse settlement
	if _, err := pool.Exec(ctx, `UPDATE positions SET quantity = 999 WHERE id = $1`, p1.ID); err == nil {
		t.Fatalf("expected DB trigger to block position quantity mutation")
	}
	if _, err := svcs.Position.Settle(ctx, cr.ID, p1.ID); err != nil {
		t.Fatalf("Settle p1: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE positions SET settled = FALSE WHERE id = $1`, p1.ID); err == nil {
		t.Fatalf("expected DB trigger to block reverse settlement")
	}

	// Non-zero wallet cannot be closed
	if _, err := svcs.Wallet.Close(ctx, cr.ID, wal.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict closing wallet with balance 150, got %v", err)
	}

	// Concurrent Usage race test on live PostgreSQL (5 goroutines x 40 against 150 -> 3 succeed, 30 left)
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, uErr := svcs.Usage.Create(ctx, cr.ID, usage.CreateInput{
				DomainID: dom.ID, WalletID: wal.ID, Quantity: "40",
				Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "live-conc"},
			})
			if uErr == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 3 {
		t.Fatalf("expected 3 concurrent usages to succeed against 150, got %d", okCount)
	}

	bal, err := svcs.Wallet.GetBalance(ctx, cr.ID, wal.ID)
	if err != nil || !bal.AvailableBalance.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("expected available balance 30, got %v %+v", err, bal)
	}

	// Bulk settle remaining unsettled position
	bulk, err := svcs.Position.BulkSettle(ctx, cr.ID, position.BulkSettleInput{WalletID: wal.ID})
	if err != nil || len(bulk.Outcomes) != 1 || bulk.Outcomes[0].PositionID != p2.ID || bulk.Outcomes[0].Status != "settled" {
		t.Fatalf("unexpected bulk settle result: %v %+v", err, bulk)
	}

	// Accounting history returns 2 positions + 3 usages = 5 records
	hist, err := svcs.Wallet.GetAccountingHistory(ctx, cr.ID, userepo.AccountingFilter{WalletID: wal.ID, Page: 1, Size: 20})
	if err != nil || hist.Meta.Total != 5 {
		t.Fatalf("expected 5 accounting records, got %v total=%d", err, hist.Meta.Total)
	}

	// DB trigger blocks Usage UPDATE and DELETE
	usagesList, err := svcs.Usage.List(ctx, cr.ID, userepo.UsageFilter{WalletID: wal.ID, Page: 1, Size: 10})
	if err != nil || len(usagesList.Items) == 0 {
		t.Fatalf("List usages: %v", err)
	}
	uID := usagesList.Items[0].ID
	if _, err := pool.Exec(ctx, `UPDATE usages SET quantity = 1 WHERE id = $1`, uID); err == nil {
		t.Fatalf("expected DB trigger to block usage update")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM usages WHERE id = $1`, uID); err == nil {
		t.Fatalf("expected DB trigger to block usage delete")
	}
}

func TestLivePostgresConversion(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: "live-admin"})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	ngn, _ := svcs.ValueUnit.GetByCode(ctx, "NGN")
	cr, _, _, _ := svcs.Creator.CreateCreator(ctx, "Live Conv Creator", "default")
	cvUSD, _ := svcs.CustomValue.Create(ctx, cr.ID, custom_value.CreateInput{
		Code: "LiveRP_" + cr.ID[:8], Name: "Live RP", BackingValueUnitID: usd.ID, BackingAmount: "0.50",
	})
	cvNGN, _ := svcs.CustomValue.Create(ctx, cr.ID, custom_value.CreateInput{
		Code: "LivePC_" + cr.ID[:8], Name: "Live PC", BackingValueUnitID: ngn.ID, BackingAmount: "5",
	})

	_, err = svcs.Conversion.UpsertProvider(ctx, "admin", conversion.UpsertProviderInput{
		Code: "live_p1", Name: "Live P1", Supported: true, MaxRateAgeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("UpsertProvider: %v", err)
	}
	if _, err := svcs.Conversion.UpdatePlatformPreferences(ctx, "admin", []string{"live_p1"}); err != nil {
		t.Fatalf("UpdatePlatformPreferences: %v", err)
	}
	svcs.ProviderRegistry.Register("live_p1", &stubRateProvider{
		quote: providers.RateQuote{Rate: decimal.NewFromInt(1600), Timestamp: cr.CreatedAt.Add(1 * time.Second)},
	})

	// Re-register with fresh timestamp
	svcs.ProviderRegistry.Register("live_p1", &stubRateProvider{
		quote: providers.RateQuote{Rate: decimal.NewFromInt(1600), Timestamp: timeNowUTC()},
	})

	conv, err := svcs.Conversion.Convert(ctx, cr.ID, conversion.ConvertInput{
		SourceType: models.ConversionValueKindCustomValue, SourceID: cvUSD.ID, SourceAmount: "10",
		DestinationType: models.ConversionValueKindCustomValue, DestinationID: cvNGN.ID,
	})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if !conv.DestinationAmount.Equal(decimal.NewFromInt(1600)) {
		t.Fatalf("expected 1600, got %s", conv.DestinationAmount.String())
	}

	// DB trigger blocks UPDATE and DELETE on conversions and trials
	if _, err := pool.Exec(ctx, `UPDATE conversions SET provider_used = 'hacked' WHERE id = $1`, conv.ID); err == nil {
		t.Fatalf("expected DB trigger to block conversion update")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM conversion_provider_trials WHERE conversion_id = $1`, conv.ID); err == nil {
		t.Fatalf("expected DB trigger to block conversion trial delete")
	}
}

func timeNowUTC() time.Time {
	return time.Now().UTC()
}

func TestLiveExternalConversionProviders(t *testing.T) {
	if os.Getenv("RUN_LIVE_EXTERNAL_PROVIDER_TESTS") != "1" {
		t.Skip("set RUN_LIVE_EXTERNAL_PROVIDER_TESTS=1 to run live external HTTP provider tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	if _, err := svcs.Conversion.UpdatePlatformPreferences(ctx, "admin", []string{"open_er_api", "frankfurter", "coingecko"}); err != nil {
		t.Fatalf("UpdatePlatformPreferences: %v", err)
	}

	cr, _, _, err := svcs.Creator.CreateCreator(ctx, "Live Ext Conv", "default")
	if err != nil {
		t.Fatalf("CreateCreator: %v", err)
	}

	conv, err := svcs.Conversion.Convert(ctx, cr.ID, conversion.ConvertInput{
		SourceType:      models.ConversionValueKindValueUnit,
		SourceID:        "vu-usd",
		SourceAmount:    "10",
		DestinationType: models.ConversionValueKindValueUnit,
		DestinationID:   "vu-ngn",
	})
	if err != nil {
		t.Fatalf("Convert USD->NGN: %v", err)
	}
	if conv.ProviderUsed != "open_er_api" || !conv.DestinationAmount.GreaterThan(decimal.Zero) {
		t.Fatalf("unexpected conversion result: %+v", conv)
	}
	t.Logf("Live USD->NGN: 10 USD = %s NGN (provider=%s, rate=%s)", conv.DestinationAmount.String(), conv.ProviderUsed, conv.AppliedRate.String())
}

func TestLivePostgresLocalization(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	crA, _, _, _ := svcs.Creator.CreateCreator(ctx, "Live Loc A", "k")
	crB, _, _, _ := svcs.Creator.CreateCreator(ctx, "Live Loc B", "k")
	cvA, _ := svcs.CustomValue.Create(ctx, crA.ID, custom_value.CreateInput{Code: "LA_" + crA.ID[:8], Name: "LA", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := svcs.CustomValue.Create(ctx, crB.ID, custom_value.CreateInput{Code: "LB_" + crB.ID[:8], Name: "LB", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	domA, _ := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Live Dom A"})
	domB, _ := svcs.Domain.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Live Dom B"})

	wBInd, _ := svcs.Wallet.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "live-ind-1"})
	ob, err := svcs.Localization.CreateOnboard(ctx, crB.ID, domB.ID, "Live Onboard", "")
	if err != nil {
		t.Fatalf("CreateOnboard: %v", err)
	}
	if _, err := svcs.Localization.AddOnboardMembers(ctx, crB.ID, ob.ID, []string{wBInd.ID}); err != nil {
		t.Fatalf("AddOnboardMembers: %v", err)
	}

	integ, err := svcs.Localization.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID,
		OnboardID: ob.ID, AllowAToB: true,
		Terms: models.IntegrationTerms{
			AToB: models.DirectionTerms{
				AllowPrepaid: true, AllowPostpaid: true,
				MinPostpaidPurchase: decimal.NewFromInt(10), MaxOutstandingPostpaid: decimal.NewFromInt(100),
			},
		},
	})
	if err != nil {
		t.Fatalf("ProposeIntegration: %v", err)
	}
	if _, err := svcs.Localization.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID); err != nil {
		t.Fatalf("AcceptIntegration: %v", err)
	}
	if _, err := svcs.Localization.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPostpaid, Quantity: "25",
	}); err != nil {
		t.Fatalf("PurchasePosition: %v", err)
	}
	sum, err := svcs.Localization.GetPostpaidObligationSummary(ctx, crB.ID, integ.ID, domB.ID, domA.ID)
	if err != nil || !sum.OutstandingAmount.Equal(decimal.NewFromInt(25)) || !sum.RemainingCapacity.Equal(decimal.NewFromInt(75)) {
		t.Fatalf("unexpected postpaid summary: %v %+v", err, sum)
	}

	// Prepaid PurchasePosition is rejected (postpaid only)
	if _, err := svcs.Localization.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
		IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID,
		Arrangement: models.PurchasingArrangementPrepaid, Quantity: "15",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for prepaid PurchasePosition, got %v", err)
	}

	// Live expressive filter-based bulk onboarding (balance range + created_at)
	wBInd2, _ := svcs.Wallet.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "live-ind-2"})
	_, _ = svcs.Position.Create(ctx, crB.ID, position.CreateInput{DomainID: domB.ID, WalletID: wBInd2.ID, Quantity: "80"})
	minBal := decimal.NewFromInt(50)
	maxBal := decimal.NewFromInt(100)
	obLiveFilt, _ := svcs.Localization.CreateOnboard(ctx, crB.ID, domB.ID, "Live Filtered", "")
	added, err := svcs.Localization.BulkAddOnboardMembersByFilter(ctx, crB.ID, obLiveFilt.ID, localization.OnboardWalletFilter{
		MinBalance: &minBal,
		MaxBalance: &maxBal,
	})
	if err != nil || len(added) != 1 || added[0].WalletID != wBInd2.ID {
		t.Fatalf("expected 1 wallet in live balance range [50,100], got %v %+v", err, added)
	}
}

func TestLivePostgresAtomicityAndRollback(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	// 1. Verify RunInTx rolls back earlier writes when a later step fails
	cr, _, _, err := svcs.Creator.CreateCreator(ctx, "Atomicity Creator", "k")
	if err != nil {
		t.Fatalf("CreateCreator: %v", err)
	}
	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	cv, _ := svcs.CustomValue.Create(ctx, cr.ID, custom_value.CreateInput{
		Code: "ATM_" + cr.ID[:8], Name: "ATM", BackingValueUnitID: usd.ID, BackingAmount: "1",
	})
	dom, _ := svcs.Domain.Create(ctx, cr.ID, domain.CreateInput{CustomValueID: cv.ID, Name: "ATM Dom"})

	err = dbs.WithPostgresTxContext(ctx, pool, func(txCtx context.Context) error {
		if _, err := svcs.Wallet.Create(txCtx, cr.ID, wallet.CreateInput{
			DomainID: dom.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "rolled-back-user",
		}); err != nil {
			return err
		}
		return errors.New("simulated mid-transaction failure")
	})
	if err == nil {
		t.Fatalf("expected simulated tx failure")
	}
	var walCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM wallets WHERE domain_id = $1 AND owner_id = 'rolled-back-user'`, dom.ID).Scan(&walCount); err != nil {
		t.Fatalf("query wallets: %v", err)
	}
	if walCount != 0 {
		t.Fatalf("expected 0 wallets after tx rollback, got %d", walCount)
	}

	// 2. Verify failed Usage leaves zero partial rows and balance unchanged
	w, _ := svcs.Wallet.Create(ctx, cr.ID, wallet.CreateInput{
		DomainID: dom.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "atm-user",
	})
	_, _ = svcs.Position.Create(ctx, cr.ID, position.CreateInput{DomainID: dom.ID, WalletID: w.ID, Quantity: "20"})
	if _, err := svcs.Usage.Create(ctx, cr.ID, usage.CreateInput{
		DomainID: dom.ID, WalletID: w.ID, Quantity: "25",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "atm-fail"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on overspend, got %v", err)
	}
	bal, _ := svcs.Wallet.GetBalance(ctx, cr.ID, w.ID)
	if !bal.AvailableBalance.Equal(decimal.NewFromInt(20)) {
		t.Fatalf("expected balance 20 unchanged after failed usage, got %s", bal.AvailableBalance.String())
	}
}

func TestLivePostgresProjectWideConcurrencyAndAtomicity(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	crA, _, _, _ := svcs.Creator.CreateCreator(ctx, "Conc A", "k")
	crB, _, _, _ := svcs.Creator.CreateCreator(ctx, "Conc B", "k")
	cvA, _ := svcs.CustomValue.Create(ctx, crA.ID, custom_value.CreateInput{Code: "CA_" + crA.ID[:8], Name: "CA", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := svcs.CustomValue.Create(ctx, crB.ID, custom_value.CreateInput{Code: "CB_" + crB.ID[:8], Name: "CB", BackingValueUnitID: usd.ID, BackingAmount: "1"})

	// 1. Concurrent Domain.Create on the same CustomValue -> exactly 1 succeeds
	var domA *models.Domain
	var wg sync.WaitGroup
	var mu sync.Mutex
	domWins := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, dErr := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Conc Dom A"})
			if dErr == nil {
				mu.Lock()
				domWins++
				domA = d
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if domWins != 1 || domA == nil {
		t.Fatalf("expected exactly 1 domain created concurrently, got %d", domWins)
	}

	domB, _ := svcs.Domain.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Conc Dom B"})
	obB, _ := svcs.Localization.CreateOnboard(ctx, crB.ID, domB.ID, "Conc Onboard", "")
	integ, _ := svcs.Localization.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID, OnboardID: obB.ID, AllowAToB: true,
		Terms: models.IntegrationTerms{
			AToB: models.DirectionTerms{
				AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(10), MaxOutstandingPostpaid: decimal.NewFromInt(100),
			},
		},
	})
	_, _ = svcs.Localization.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID)

	// 2. Concurrent EstablishOrGetIntegratedWallet -> all return same wallet ID, 0 duplicates
	walletIDs := make(map[string]struct{})
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w, wErr := svcs.Localization.EstablishOrGetIntegratedWallet(ctx, crB.ID, integ.ID, domB.ID, domA.ID)
			if wErr != nil {
				t.Errorf("EstablishOrGetIntegratedWallet err: %v", wErr)
				return
			}
			mu.Lock()
			walletIDs[w.ID] = struct{}{}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if len(walletIDs) != 1 {
		t.Fatalf("expected 1 unique integrated wallet across concurrent calls, got %d", len(walletIDs))
	}

	// 3. Concurrent postpaid PurchasePosition (4 x 40 against max 100) -> at most 2 succeed (80 <= 100)
	purchWins := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, pErr := svcs.Localization.PurchasePosition(ctx, crB.ID, localization.PurchasePositionInput{
				IntegrationID: integ.ID, PurchasingDomainID: domB.ID, SellingDomainID: domA.ID, Quantity: "40",
			})
			if pErr == nil {
				mu.Lock()
				purchWins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if purchWins != 2 {
		t.Fatalf("expected exactly 2 concurrent purchases to succeed against max 100, got %d", purchWins)
	}

	// 4. Concurrent Wallet.Close vs Position.Create -> never a closed wallet with non-zero balance
	wRace, _ := svcs.Wallet.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: domA.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "race-user",
	})
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = svcs.Wallet.Close(ctx, crA.ID, wRace.ID)
	}()
	go func() {
		defer wg.Done()
		_, _ = svcs.Position.Create(ctx, crA.ID, position.CreateInput{DomainID: domA.ID, WalletID: wRace.ID, Quantity: "10"})
	}()
	wg.Wait()
	wFinal, _ := svcs.Wallet.Get(ctx, crA.ID, wRace.ID)
	bFinal, _ := svcs.Wallet.GetBalance(ctx, crA.ID, wRace.ID)
	if wFinal.Status == models.WalletStatusClosed && !bFinal.AvailableBalance.IsZero() {
		t.Fatalf("invariant violated: closed wallet has non-zero balance %s", bFinal.AvailableBalance.String())
	}
}

func TestLivePostgresBarterExchange(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	crA, _, _, _ := svcs.Creator.CreateCreator(ctx, "Live Barter A", "k")
	crB, _, _, _ := svcs.Creator.CreateCreator(ctx, "Live Barter B", "k")
	cvA, _ := svcs.CustomValue.Create(ctx, crA.ID, custom_value.CreateInput{Code: "BA_" + crA.ID[:8], Name: "BA", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := svcs.CustomValue.Create(ctx, crB.ID, custom_value.CreateInput{Code: "BB_" + crB.ID[:8], Name: "BB", BackingValueUnitID: usd.ID, BackingAmount: "2"})
	domA, _ := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "Barter Dom A"})
	domB, _ := svcs.Domain.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "Barter Dom B"})

	wBInd, _ := svcs.Wallet.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "barter-holder-1"})
	_, _ = svcs.Position.Create(ctx, crB.ID, position.CreateInput{DomainID: domB.ID, WalletID: wBInd.ID, Quantity: "5"})

	obB, _ := svcs.Localization.CreateOnboard(ctx, crB.ID, domB.ID, "Barter Onboard", "")
	_, _ = svcs.Localization.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID})

	integ, _ := svcs.Localization.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID, OnboardID: obB.ID, AllowAToB: true,
		Terms: models.IntegrationTerms{
			AToB: models.DirectionTerms{
				AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(2), MaxOutstandingPostpaid: decimal.NewFromInt(10),
			},
		},
	})
	_, _ = svcs.Localization.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID)

	// Enable auto-replenish + auto call-in for B
	_, _ = svcs.BarterExchange.UpsertPositionPurchasingConfig(ctx, crB.ID, integ.ID, domB.ID, domA.ID, true, []models.PositionPurchaseRule{
		{Quantity: "4", ReferenceType: "localized-integration", ReferenceID: "live-pp"},
	})
	_, _ = svcs.BarterExchange.UpsertAutoCallInConfig(ctx, crB.ID, integ.ID, domB.ID, true, []int64{5, 10}, 2)

	ex, err := svcs.BarterExchange.Initiate(ctx, crA.ID, barter_exchange.InitiateInput{
		IntegrationID: integ.ID, ParticipatingHolderID: "barter-holder-1", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("BarterExchange.Initiate: %v", err)
	}
	if ex.Status != models.BarterStatusExecuted {
		t.Fatalf("expected auto call-in to execute BarterExchange, got status=%s", ex.Status)
	}

	intBal, _ := svcs.Wallet.GetBalance(ctx, crA.ID, ex.IntegratedWalletID)
	partBal, _ := svcs.Wallet.GetBalance(ctx, crB.ID, wBInd.ID)
	if !intBal.AvailableBalance.Equal(decimal.NewFromInt(2)) || !partBal.AvailableBalance.Equal(decimal.NewFromInt(4)) {
		t.Fatalf("unexpected live barter balances: int=%s part=%s", intBal.AvailableBalance.String(), partBal.AvailableBalance.String())
	}
}

func TestLivePostgresBarterExchangeConcurrencyAndAtomicity(t *testing.T) {
	if os.Getenv("RUN_LIVE_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_LIVE_POSTGRES_TESTS=1 to run live PostgreSQL integration tests")
	}
	_ = godotenv.Load("../../.env")

	ctx := context.Background()
	pool, err := dbs.InitPostgresPool(ctx, dbs.NewPostgresConfigFromEnv())
	if err != nil {
		t.Fatalf("InitPostgresPool: %v", err)
	}
	defer pool.Close()

	driver := &storage.Driver{Active: storage.DriverPostgres, Postgres: pool}
	svcs, err := services.NewContainer(ctx, driver, config.Config{PlatformAdminKey: os.Getenv("PLATFORM_ADMIN_KEY")})
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer svcs.Shutdown()

	usd, _ := svcs.ValueUnit.GetByCode(ctx, "USD")
	crA, _, _, _ := svcs.Creator.CreateCreator(ctx, "Barter Conc A", "k")
	crB, _, _, _ := svcs.Creator.CreateCreator(ctx, "Barter Conc B", "k")
	cvA, _ := svcs.CustomValue.Create(ctx, crA.ID, custom_value.CreateInput{Code: "BCA_" + crA.ID[:8], Name: "BCA", BackingValueUnitID: usd.ID, BackingAmount: "1"})
	cvB, _ := svcs.CustomValue.Create(ctx, crB.ID, custom_value.CreateInput{Code: "BCB_" + crB.ID[:8], Name: "BCB", BackingValueUnitID: usd.ID, BackingAmount: "2"})
	domA, _ := svcs.Domain.Create(ctx, crA.ID, domain.CreateInput{CustomValueID: cvA.ID, Name: "BC Dom A"})
	domB, _ := svcs.Domain.Create(ctx, crB.ID, domain.CreateInput{CustomValueID: cvB.ID, Name: "BC Dom B"})

	wBInd, _ := svcs.Wallet.Create(ctx, crB.ID, wallet.CreateInput{DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "bc-holder"})
	_, _ = svcs.Position.Create(ctx, crB.ID, position.CreateInput{DomainID: domB.ID, WalletID: wBInd.ID, Quantity: "10"})

	obB, _ := svcs.Localization.CreateOnboard(ctx, crB.ID, domB.ID, "BC Onboard", "")
	_, _ = svcs.Localization.AddOnboardMembers(ctx, crB.ID, obB.ID, []string{wBInd.ID})

	integ, _ := svcs.Localization.ProposeIntegration(ctx, crA.ID, localization.ProposeIntegrationInput{
		DomainAID: domA.ID, DomainBID: domB.ID, ProposingDomainID: domA.ID, OnboardID: obB.ID, AllowAToB: true,
		Terms: models.IntegrationTerms{
			AToB: models.DirectionTerms{
				AllowPostpaid: true, MinPostpaidPurchase: decimal.NewFromInt(2), MaxOutstandingPostpaid: decimal.NewFromInt(50),
			},
		},
	})
	_, _ = svcs.Localization.AcceptIntegration(ctx, crB.ID, integ.ID, domB.ID)

	iw, _ := svcs.Localization.EstablishOrGetIntegratedWallet(ctx, crB.ID, integ.ID, domB.ID, domA.ID)
	_, _ = svcs.Position.Create(ctx, crA.ID, position.CreateInput{DomainID: domA.ID, WalletID: iw.ID, Quantity: "20"})

	// 1. Concurrent CallIn on the same BarterExchange -> exactly 1 succeeds, Usages recorded once
	ex1, err := svcs.BarterExchange.Initiate(ctx, crA.ID, barter_exchange.InitiateInput{
		IntegrationID: integ.ID, ParticipatingHolderID: "bc-holder", RequestedAmount: "4",
	})
	if err != nil {
		t.Fatalf("Initiate ex1: %v", err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	callInWins := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if resEx, cErr := svcs.BarterExchange.CallIn(ctx, crB.ID, ex1.ID); cErr == nil && resEx.Status == models.BarterStatusExecuted {
				mu.Lock()
				callInWins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if callInWins != 4 {
		t.Fatalf("expected all 4 concurrent CallIns to return idempotent executed status, got %d", callInWins)
	}
	ex1Attempts, _ := svcs.BarterExchange.ListCallInAttempts(ctx, crB.ID, ex1.ID)
	if len(ex1Attempts) != 1 || ex1Attempts[0].Outcome != models.TrialOutcomeSucceeded {
		t.Fatalf("expected exactly 1 succeeded call-in attempt across 4 concurrent calls, got %+v", ex1Attempts)
	}

	// 2. Concurrent Cancel vs CallIn -> one consistent terminal state (executed OR cancelled)
	ex2, err := svcs.BarterExchange.Initiate(ctx, crA.ID, barter_exchange.InitiateInput{
		IntegrationID: integ.ID, ParticipatingHolderID: "bc-holder", RequestedAmount: "4",
	})
	if err != nil {
		t.Fatalf("Initiate ex2: %v", err)
	}
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = svcs.BarterExchange.CallIn(ctx, crB.ID, ex2.ID)
	}()
	go func() {
		defer wg.Done()
		_, _ = svcs.BarterExchange.Cancel(ctx, crA.ID, ex2.ID)
	}()
	wg.Wait()

	finalEx2, _ := svcs.BarterExchange.Get(ctx, crA.ID, ex2.ID)
	if finalEx2.Status != models.BarterStatusExecuted && finalEx2.Status != models.BarterStatusCancelled {
		t.Fatalf("expected executed or cancelled after Cancel vs CallIn race, got %s", finalEx2.Status)
	}

	// 3. Live PostgreSQL WalletBalancing failure rolls back Barter Obligation Usage atomically
	_, _ = svcs.BarterExchange.UpsertWalletBalancingConfig(ctx, crB.ID, integ.ID, domB.ID, true, false, []models.WalletBalancingRule{
		{Amount: "999", ReferenceType: models.ReferenceTypeBarter, ReferenceID: "live-wb-fail"},
	})
	ex3, err := svcs.BarterExchange.Initiate(ctx, crA.ID, barter_exchange.InitiateInput{
		IntegrationID: integ.ID, ParticipatingHolderID: "bc-holder", RequestedAmount: "2",
	})
	if err != nil {
		t.Fatalf("Initiate ex3: %v", err)
	}
	intBalBefore, _ := svcs.Wallet.GetBalance(ctx, crA.ID, iw.ID)
	if _, err := svcs.BarterExchange.CallIn(ctx, crB.ID, ex3.ID); err == nil {
		t.Fatalf("expected CallIn ex3 to fail due to wallet balancing overspend")
	}
	intBalAfter, _ := svcs.Wallet.GetBalance(ctx, crA.ID, iw.ID)
	if !intBalAfter.AvailableBalance.Equal(intBalBefore.AvailableBalance) {
		t.Fatalf("expected integrated wallet balance %s unchanged after rollback, got %s", intBalBefore.AvailableBalance.String(), intBalAfter.AvailableBalance.String())
	}

	// 4. Live PostgreSQL ProcessDueAutoCallIns + DueCallInOnly listing
	_, _ = svcs.BarterExchange.UpsertWalletBalancingConfig(ctx, crB.ID, integ.ID, domB.ID, false, false, nil)
	_, _ = svcs.BarterExchange.UpsertAutoCallInConfig(ctx, crB.ID, integ.ID, domB.ID, true, []int64{1, 2}, 2)
	_, _ = svcs.Position.Create(ctx, crB.ID, position.CreateInput{
		DomainID: domB.ID, WalletID: wBInd.ID, Quantity: "500",
	})
	ex4, err := svcs.BarterExchange.Initiate(ctx, crA.ID, barter_exchange.InitiateInput{
		IntegrationID: integ.ID, ParticipatingHolderID: "bc-holder", RequestedAmount: "200",
	})
	if err != nil {
		t.Fatalf("Initiate ex4: %v", err)
	}
	if ex4.Status != models.BarterStatusReadyForCallIn || ex4.RetryAttemptCount != 1 || ex4.NextRetryAt == nil {
		t.Fatalf("expected ex4 retry 1 scheduled, got %+v", ex4)
	}
	time.Sleep(1100 * time.Millisecond)
	_, _ = svcs.Position.Create(ctx, crA.ID, position.CreateInput{
		DomainID: domA.ID, WalletID: iw.ID, Quantity: "300",
	})
	dueList, err := svcs.BarterExchange.List(ctx, crB.ID, barterrepo.ExchangeFilter{
		PurchasingDomainID: domB.ID, DueCallInOnly: true,
	})
	if err != nil {
		t.Fatalf("List DueCallInOnly: %v", err)
	}
	foundDue := false
	for _, item := range dueList.Items {
		if item.ID == ex4.ID {
			foundDue = true
			break
		}
	}
	if !foundDue {
		t.Fatalf("expected ex4 in DueCallInOnly list, got %+v", dueList.Items)
	}
	processed, err := svcs.BarterExchange.ProcessDueAutoCallIns(ctx, 50)
	if err != nil || processed < 1 {
		t.Fatalf("expected ProcessDueAutoCallIns >= 1, got %d err=%v", processed, err)
	}
	finalEx4, _ := svcs.BarterExchange.Get(ctx, crB.ID, ex4.ID)
	if finalEx4.Status != models.BarterStatusExecuted || finalEx4.NextRetryAt != nil {
		t.Fatalf("expected ex4 executed with nil NextRetryAt, got %+v", finalEx4)
	}
}
