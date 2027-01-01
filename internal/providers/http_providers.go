package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func defaultHTTPClient() *http.Client {
	return &http.Client{Timeout: 8 * time.Second}
}

// OpenERAPIProvider fetches fiat exchange rates from open.er-api.com (free, no API key).
type OpenERAPIProvider struct {
	BaseURL string
	Client  *http.Client
}

// NewOpenERAPIProvider creates an OpenERAPIProvider with default settings.
func NewOpenERAPIProvider() *OpenERAPIProvider {
	return &OpenERAPIProvider{
		BaseURL: "https://open.er-api.com/v6/latest",
		Client:  defaultHTTPClient(),
	}
}

func (p *OpenERAPIProvider) GetRate(ctx context.Context, fromCode, toCode string) (RateQuote, error) {
	from := strings.ToUpper(strings.TrimSpace(fromCode))
	to := strings.ToUpper(strings.TrimSpace(toCode))
	url := fmt.Sprintf("%s/%s", strings.TrimRight(p.BaseURL, "/"), from)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return RateQuote{}, fmt.Errorf("build request: %w", err)
	}
	client := p.Client
	if client == nil {
		client = defaultHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return RateQuote{}, fmt.Errorf("open_er_api request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RateQuote{}, fmt.Errorf("open_er_api status %d", resp.StatusCode)
	}

	var body struct {
		Result           string             `json:"result"`
		TimeLastUpdateTS int64              `json:"time_last_update_unix"`
		Rates            map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return RateQuote{}, fmt.Errorf("decode open_er_api response: %w", err)
	}
	if body.Result != "success" {
		return RateQuote{}, fmt.Errorf("open_er_api returned result %q", body.Result)
	}
	rawRate, ok := body.Rates[to]
	if !ok || rawRate <= 0 {
		return RateQuote{}, fmt.Errorf("open_er_api missing rate for %s->%s", from, to)
	}

	ts := time.Now().UTC()
	if body.TimeLastUpdateTS > 0 {
		ts = time.Unix(body.TimeLastUpdateTS, 0).UTC()
	}
	meta, _ := json.Marshal(map[string]any{"provider": "open_er_api", "from": from, "to": to})
	return RateQuote{
		Rate:      decimal.NewFromFloat(rawRate),
		Timestamp: ts,
		Metadata:  meta,
	}, nil
}

// FrankfurterProvider fetches ECB fiat exchange rates from api.frankfurter.app (free, no API key).
type FrankfurterProvider struct {
	BaseURL string
	Client  *http.Client
}

// NewFrankfurterProvider creates a FrankfurterProvider with default settings.
func NewFrankfurterProvider() *FrankfurterProvider {
	return &FrankfurterProvider{
		BaseURL: "https://api.frankfurter.app/latest",
		Client:  defaultHTTPClient(),
	}
}

func (p *FrankfurterProvider) GetRate(ctx context.Context, fromCode, toCode string) (RateQuote, error) {
	from := strings.ToUpper(strings.TrimSpace(fromCode))
	to := strings.ToUpper(strings.TrimSpace(toCode))
	url := fmt.Sprintf("%s?from=%s&to=%s", strings.TrimRight(p.BaseURL, "/"), from, to)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return RateQuote{}, fmt.Errorf("build request: %w", err)
	}
	client := p.Client
	if client == nil {
		client = defaultHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return RateQuote{}, fmt.Errorf("frankfurter request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RateQuote{}, fmt.Errorf("frankfurter status %d", resp.StatusCode)
	}

	var body struct {
		Date  string             `json:"date"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return RateQuote{}, fmt.Errorf("decode frankfurter response: %w", err)
	}
	rawRate, ok := body.Rates[to]
	if !ok || rawRate <= 0 {
		return RateQuote{}, fmt.Errorf("frankfurter missing rate for %s->%s", from, to)
	}

	meta, _ := json.Marshal(map[string]any{"provider": "frankfurter", "date": body.Date})
	return RateQuote{
		Rate:      decimal.NewFromFloat(rawRate),
		Timestamp: time.Now().UTC(),
		Metadata:  meta,
	}, nil
}

// CoinGeckoProvider fetches crypto-to-fiat/crypto rates from api.coingecko.com (free public API).
type CoinGeckoProvider struct {
	BaseURL string
	Client  *http.Client
}

// NewCoinGeckoProvider creates a CoinGeckoProvider with default settings.
func NewCoinGeckoProvider() *CoinGeckoProvider {
	return &CoinGeckoProvider{
		BaseURL: "https://api.coingecko.com/api/v3/simple/price",
		Client:  defaultHTTPClient(),
	}
}

var coinGeckoIDs = map[string]string{
	"BTC":  "bitcoin",
	"ETH":  "ethereum",
	"USDT": "tether",
	"USDC": "usd-coin",
}

func (p *CoinGeckoProvider) GetRate(ctx context.Context, fromCode, toCode string) (RateQuote, error) {
	from := strings.ToUpper(strings.TrimSpace(fromCode))
	to := strings.ToLower(strings.TrimSpace(toCode))

	cgID, ok := coinGeckoIDs[from]
	if !ok {
		return RateQuote{}, fmt.Errorf("coingecko unsupported source symbol %s", from)
	}

	url := fmt.Sprintf("%s?ids=%s&vs_currencies=%s", strings.TrimRight(p.BaseURL, "/"), cgID, to)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return RateQuote{}, fmt.Errorf("build request: %w", err)
	}
	client := p.Client
	if client == nil {
		client = defaultHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return RateQuote{}, fmt.Errorf("coingecko request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RateQuote{}, fmt.Errorf("coingecko status %d", resp.StatusCode)
	}

	var body map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return RateQuote{}, fmt.Errorf("decode coingecko response: %w", err)
	}
	rawRate := body[cgID][to]
	if rawRate <= 0 {
		return RateQuote{}, fmt.Errorf("coingecko missing rate for %s->%s", from, to)
	}

	meta, _ := json.Marshal(map[string]any{"provider": "coingecko", "coin_id": cgID, "vs": to})
	return RateQuote{
		Rate:      decimal.NewFromFloat(rawRate),
		Timestamp: time.Now().UTC(),
		Metadata:  meta,
	}, nil
}
