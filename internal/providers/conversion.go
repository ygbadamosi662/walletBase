package providers

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// RateQuote represents a conversion rate returned by an external provider adapter.
type RateQuote struct {
	Rate      decimal.Decimal `json:"rate"`
	Timestamp time.Time       `json:"timestamp"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
}

// ConversionRateProvider defines the contract for external exchange-rate providers.
type ConversionRateProvider interface {
	GetRate(ctx context.Context, fromCode, toCode string) (RateQuote, error)
}

// ProviderRegistry stores registered ConversionRateProvider adapters by provider code.
type ProviderRegistry struct {
	mu       sync.RWMutex
	adapters map[string]ConversionRateProvider
}

// NewProviderRegistry creates an empty ProviderRegistry.
func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{
		adapters: make(map[string]ConversionRateProvider),
	}
}

// Register binds a ConversionRateProvider to a normalized provider code.
func (r *ProviderRegistry) Register(code string, adapter ConversionRateProvider) {
	if r == nil || adapter == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(code))
	if norm == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters[norm] = adapter
}

// Get retrieves the ConversionRateProvider for a provider code.
func (r *ProviderRegistry) Get(code string) (ConversionRateProvider, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[strings.ToLower(strings.TrimSpace(code))]
	return a, ok
}
