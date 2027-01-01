package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/custom_value"
	"wallet-base/internal/services/domain"
	"wallet-base/internal/services/position"
	"wallet-base/internal/services/usage"
	"wallet-base/internal/services/value_unit"
	"wallet-base/internal/services/wallet"
	posrepo "wallet-base/internal/storage/repositories/position"
	userepo "wallet-base/internal/storage/repositories/usage"
)

func TestCreatorAndValueUnitNegativePaths(t *testing.T) {
	ts := newTestSuite()
	ctx := context.Background()

	// Creator validation & auth failures
	if _, _, _, err := ts.cr.CreateCreator(ctx, "   ", ""); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty creator name, got %v", err)
	}
	crA, credA, keyA, err := ts.cr.CreateCreator(ctx, "Creator A", "primary")
	if err != nil {
		t.Fatalf("CreateCreator A: %v", err)
	}
	crB, _, _, err := ts.cr.CreateCreator(ctx, "Creator B", "primary")
	if err != nil {
		t.Fatalf("CreateCreator B: %v", err)
	}

	for _, badKey := range []string{"", "nodot", "wb_unknown.secret", keyA[:len(keyA)-4] + "0000"} {
		if _, _, err := ts.cr.ValidateAPIKey(ctx, badKey); !errors.Is(err, models.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized for key %q, got %v", badKey, err)
		}
	}

	// Non-owner cannot rotate or revoke
	if _, _, err := ts.cr.RotateCredential(ctx, crB.ID, credA.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on non-owner RotateCredential, got %v", err)
	}
	if err := ts.cr.RevokeCredential(ctx, crB.ID, credA.ID); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on non-owner RevokeCredential, got %v", err)
	}

	// Rotate revokes old key and activates new key
	_, newKeyA, err := ts.cr.RotateCredential(ctx, crA.ID, credA.ID)
	if err != nil {
		t.Fatalf("RotateCredential: %v", err)
	}
	if _, _, err := ts.cr.ValidateAPIKey(ctx, keyA); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatalf("expected old rotated key to be unauthorized, got %v", err)
	}
	if _, _, err := ts.cr.ValidateAPIKey(ctx, newKeyA); err != nil {
		t.Fatalf("expected new rotated key to succeed, got %v", err)
	}

	// ValueUnit validation & error paths
	if _, err := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "BAD$CODE", Name: "", Category: "invalid", Decimals: 99,
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid ValueUnit fields, got %v", err)
	}
	if _, err := ts.vu.GetByID(ctx, ""); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty value_unit_id, got %v", err)
	}
	if _, err := ts.vu.GetByCode(ctx, "NOPE"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown code, got %v", err)
	}
	if _, err := ts.vu.Deactivate(ctx, "admin", "missing-id"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("expected ErrNotFound deactivating missing value unit, got %v", err)
	}
}

func TestCustomValueDomainWalletNegativeTransitions(t *testing.T) {
	ts := newTestSuite()
	ctx := context.Background()

	crA, _, _, _ := ts.cr.CreateCreator(ctx, "Creator A", "k")
	usd, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "USD", Name: "US Dollar", Category: models.ValueUnitCategoryFiat, Decimals: 2,
	})
	eur, _ := ts.vu.Create(ctx, "admin", value_unit.CreateInput{
		Code: "EUR", Name: "Euro", Category: models.ValueUnitCategoryFiat, Decimals: 2,
	})
	_, _ = ts.vu.Deactivate(ctx, "admin", eur.ID)

	// Cannot create CustomValue backed by inactive or missing ValueUnit
	if _, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "EU", Name: "EU", BackingValueUnitID: eur.ID, BackingAmount: "1",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for inactive backing unit, got %v", err)
	}
	if _, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "NO", Name: "NO", BackingValueUnitID: "missing-vu", BackingAmount: "1",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing backing unit, got %v", err)
	}

	cv, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "PTS", Name: "Points", BackingValueUnitID: usd.ID, BackingAmount: "1",
	})
	if err != nil {
		t.Fatalf("Create CV: %v", err)
	}
	// Duplicate code for same creator
	if _, err := ts.cv.Create(ctx, crA.ID, custom_value.CreateInput{
		Code: "PTS", Name: "Dup", BackingValueUnitID: usd.ID, BackingAmount: "2",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate custom value code, got %v", err)
	}

	// Invalid CustomValue transitions
	if _, err := ts.cv.Reactivate(ctx, crA.ID, cv.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict reactivating active CV, got %v", err)
	}
	if _, err := ts.cv.RestoreValidity(ctx, crA.ID, cv.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict restoring validity on active CV, got %v", err)
	}

	// Cannot establish domain over inactive/invalid/retired CV
	_, _ = ts.cv.Deactivate(ctx, crA.ID, cv.ID)
	if _, err := ts.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "D",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict creating domain over inactive CV, got %v", err)
	}
	_, _ = ts.cv.Reactivate(ctx, crA.ID, cv.ID)

	dom, err := ts.dom.Create(ctx, crA.ID, domain.CreateInput{
		CustomValueID: cv.ID, Name: "Domain A",
	})
	if err != nil {
		t.Fatalf("Create Domain: %v", err)
	}

	// Cannot reactivate inactive domain when CV is inactive
	_, _ = ts.dom.Deactivate(ctx, crA.ID, dom.ID)
	_, _ = ts.cv.Deactivate(ctx, crA.ID, cv.ID)
	if _, err := ts.dom.Reactivate(ctx, crA.ID, dom.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict reactivating domain while CV is inactive, got %v", err)
	}
	_, _ = ts.cv.Reactivate(ctx, crA.ID, cv.ID)
	_, _ = ts.dom.Reactivate(ctx, crA.ID, dom.ID)

	// Wallet validation & closed-wallet transitions
	if _, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: dom.ID, OwnerType: "invalid_type", OwnerID: "u1",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid wallet owner_type, got %v", err)
	}
	if _, err := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: dom.ID, OwnerType: models.WalletOwnerTypeDomain, OwnerID: "non-existent-dom",
	}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing owning domain, got %v", err)
	}

	w1, _ := ts.wal.Create(ctx, crA.ID, wallet.CreateInput{
		DomainID: dom.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "u1",
	})
	_, _ = ts.wal.Close(ctx, crA.ID, w1.ID)
	if _, err := ts.wal.Deactivate(ctx, crA.ID, w1.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict deactivating closed wallet, got %v", err)
	}
	if _, err := ts.wal.Close(ctx, crA.ID, w1.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict closing already closed wallet, got %v", err)
	}

	// Retired CV rejects Update, Deactivate, Invalidate, Retire
	_, _ = ts.cv.Retire(ctx, crA.ID, cv.ID)
	if _, err := ts.cv.Update(ctx, crA.ID, custom_value.UpdateInput{CustomValueID: cv.ID, Name: "X"}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict updating retired CV, got %v", err)
	}
	if _, err := ts.cv.Invalidate(ctx, crA.ID, cv.ID, "x"); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict invalidating retired CV, got %v", err)
	}
	if _, err := ts.cv.Retire(ctx, crA.ID, cv.ID); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict retiring already retired CV, got %v", err)
	}
}

func TestPositionAndUsageNegativeBoundaryPaths(t *testing.T) {
	s, crA, crB, domA, w1 := setupAcctFixture(t)
	ctx := context.Background()

	// Create a second domain + wallet to test cross-domain mismatch
	usd, _ := s.vu.GetByCode(ctx, "USD")
	cv2, _ := s.cv.Create(ctx, crA, custom_value.CreateInput{
		Code: "B-Credit", Name: "B Credit", BackingValueUnitID: usd.ID, BackingAmount: "1",
	})
	domB, _ := s.dom.Create(ctx, crA, domain.CreateInput{CustomValueID: cv2.ID, Name: "Domain B"})
	wB, _ := s.wal.Create(ctx, crA, wallet.CreateInput{
		DomainID: domB.ID, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-b",
	})

	// Cross-domain wallet rejected for Position and Usage
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: wB.ID, Quantity: "10",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict issuing position to wallet in different domain, got %v", err)
	}
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: wB.ID, Quantity: "10",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "x"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict recording usage on wallet in different domain, got %v", err)
	}

	// Closed wallet rejects Position and Usage
	wClosed, _ := s.wal.Create(ctx, crA, wallet.CreateInput{
		DomainID: domA, OwnerType: models.WalletOwnerTypeIndividual, OwnerID: "user-closed",
	})
	_, _ = s.wal.Close(ctx, crA, wClosed.ID)
	if _, err := s.pos.Create(ctx, crA, position.CreateInput{
		DomainID: domA, WalletID: wClosed.ID, Quantity: "10",
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict issuing position to closed wallet, got %v", err)
	}
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: wClosed.ID, Quantity: "10",
		Reference: &models.TypedReference{Type: "barter", ReferenceID: "x"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict recording usage on closed wallet, got %v", err)
	}

	// Create valid position and usage, then check non-owner reads and missing filter validation
	p1, _ := s.pos.Create(ctx, crA, position.CreateInput{DomainID: domA, WalletID: w1, Quantity: "50"})
	u1, _ := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "10",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c1"},
	})

	if _, err := s.pos.Get(ctx, crB, p1.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Position Get by non-owner, got %v", err)
	}
	if _, err := s.pos.Settle(ctx, crB, p1.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Position Settle by non-owner, got %v", err)
	}
	if _, err := s.pos.List(ctx, crA, posrepo.PositionFilter{}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation on Position List without domain_id/wallet_id, got %v", err)
	}
	if _, err := s.pos.BulkSettle(ctx, crA, position.BulkSettleInput{}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation on empty BulkSettle, got %v", err)
	}

	if _, err := s.use.Get(ctx, crB, u1.ID); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on Usage Get by non-owner, got %v", err)
	}
	if _, err := s.use.List(ctx, crA, userepo.UsageFilter{}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation on Usage List without domain_id/wallet_id, got %v", err)
	}
	if _, err := s.wal.GetBalance(ctx, crB, w1); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on GetBalance by non-owner, got %v", err)
	}
	if _, err := s.wal.GetAccountingHistory(ctx, crA, userepo.AccountingFilter{}); !errors.Is(err, models.ErrValidation) {
		t.Fatalf("expected ErrValidation on GetAccountingHistory without domain_id/wallet_id, got %v", err)
	}

	// Failed Usage does not change usage count or balance
	beforeUsages, _ := s.use.List(ctx, crA, userepo.UsageFilter{WalletID: w1})
	if _, err := s.use.Create(ctx, crA, usage.CreateInput{
		DomainID: domA, WalletID: w1, Quantity: "999",
		Reference: &models.TypedReference{Type: "coordination-cost", ReferenceID: "c-fail"},
	}); !errors.Is(err, models.ErrConflict) {
		t.Fatalf("expected ErrConflict on overspend, got %v", err)
	}
	afterUsages, _ := s.use.List(ctx, crA, userepo.UsageFilter{WalletID: w1})
	if len(afterUsages.Items) != len(beforeUsages.Items) {
		t.Fatalf("failed usage mutated usage records count")
	}
	bal, _ := s.wal.GetBalance(ctx, crA, w1)
	if !bal.AvailableBalance.Equal(decimal.NewFromInt(40)) {
		t.Fatalf("expected balance 40, got %s", bal.AvailableBalance.String())
	}
}
