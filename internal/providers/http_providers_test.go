package providers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/providers"
)

func TestOpenERAPIProvider(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result":                "success",
			"time_last_update_unix": time.Now().UTC().Unix(),
			"rates":                 map[string]float64{"NGN": 1605.5},
		})
	}))
	defer srv.Close()

	p := &providers.OpenERAPIProvider{BaseURL: srv.URL, Client: srv.Client()}
	q, err := p.GetRate(context.Background(), "USD", "NGN")
	if err != nil {
		t.Fatalf("OpenERAPIProvider.GetRate: %v", err)
	}
	if !q.Rate.Equal(decimal.NewFromFloat(1605.5)) {
		t.Fatalf("expected 1605.5, got %s", q.Rate.String())
	}
}

func TestFrankfurterProvider(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"date":  "2027-01-01",
			"rates": map[string]float64{"EUR": 0.92},
		})
	}))
	defer srv.Close()

	p := &providers.FrankfurterProvider{BaseURL: srv.URL, Client: srv.Client()}
	q, err := p.GetRate(context.Background(), "USD", "EUR")
	if err != nil {
		t.Fatalf("FrankfurterProvider.GetRate: %v", err)
	}
	if !q.Rate.Equal(decimal.NewFromFloat(0.92)) {
		t.Fatalf("expected 0.92, got %s", q.Rate.String())
	}
}

func TestCoinGeckoProvider(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bitcoin": map[string]float64{"usd": 95000.25},
		})
	}))
	defer srv.Close()

	p := &providers.CoinGeckoProvider{BaseURL: srv.URL, Client: srv.Client()}
	q, err := p.GetRate(context.Background(), "BTC", "USD")
	if err != nil {
		t.Fatalf("CoinGeckoProvider.GetRate: %v", err)
	}
	if !q.Rate.Equal(decimal.NewFromFloat(95000.25)) {
		t.Fatalf("expected 95000.25, got %s", q.Rate.String())
	}
}

func TestHTTPProvidersNegativePaths(t *testing.T) {
	ctx := context.Background()

	// HTTP 500 error
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()

	if _, err := (&providers.OpenERAPIProvider{BaseURL: errSrv.URL, Client: errSrv.Client()}).GetRate(ctx, "USD", "NGN"); err == nil {
		t.Fatalf("expected error on 500 from OpenERAPI")
	}
	if _, err := (&providers.FrankfurterProvider{BaseURL: errSrv.URL, Client: errSrv.Client()}).GetRate(ctx, "USD", "EUR"); err == nil {
		t.Fatalf("expected error on 500 from Frankfurter")
	}
	if _, err := (&providers.CoinGeckoProvider{BaseURL: errSrv.URL, Client: errSrv.Client()}).GetRate(ctx, "BTC", "USD"); err == nil {
		t.Fatalf("expected error on 500 from CoinGecko")
	}

	// Missing target currency / non-success result / unsupported coin
	badBodySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": "error",
			"rates":  map[string]float64{},
		})
	}))
	defer badBodySrv.Close()

	if _, err := (&providers.OpenERAPIProvider{BaseURL: badBodySrv.URL, Client: badBodySrv.Client()}).GetRate(ctx, "USD", "NGN"); err == nil {
		t.Fatalf("expected error on result=error from OpenERAPI")
	}
	if _, err := (&providers.FrankfurterProvider{BaseURL: badBodySrv.URL, Client: badBodySrv.Client()}).GetRate(ctx, "USD", "NGN"); err == nil {
		t.Fatalf("expected error on missing rate from Frankfurter")
	}
	if _, err := (&providers.CoinGeckoProvider{BaseURL: badBodySrv.URL, Client: badBodySrv.Client()}).GetRate(ctx, "DOGE", "USD"); err == nil {
		t.Fatalf("expected error on unsupported coin symbol in CoinGecko")
	}
}
