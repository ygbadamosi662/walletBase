package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Position is an immutable accounting record of value issued by a Domain owner to a Wallet.
type Position struct {
	ID            string          `json:"id"`
	DomainID      string          `json:"domain_id"`
	WalletID      string          `json:"wallet_id"`
	CustomValueID string          `json:"custom_value_id"`
	Quantity      decimal.Decimal `json:"quantity"`
	Settled       bool            `json:"settled"`
	SettledAt     *time.Time      `json:"settled_at,omitempty"`
	Reference     *TypedReference `json:"reference,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}
