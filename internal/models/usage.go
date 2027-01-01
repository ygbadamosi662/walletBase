package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Usage is an immutable accounting record representing value used from a Wallet's balance.
type Usage struct {
	ID            string          `json:"id"`
	DomainID      string          `json:"domain_id"`
	WalletID      string          `json:"wallet_id"`
	CustomValueID string          `json:"custom_value_id"`
	Quantity      decimal.Decimal `json:"quantity"`
	Reference     TypedReference  `json:"reference"`
	CreatedAt     time.Time       `json:"created_at"`
}

// WalletBalance summarizes a wallet's Position and Usage accounting totals.
type WalletBalance struct {
	WalletID         string          `json:"wallet_id"`
	DomainID         string          `json:"domain_id"`
	CustomValueID    string          `json:"custom_value_id"`
	TotalPositions   decimal.Decimal `json:"total_positions"`
	TotalUsages      decimal.Decimal `json:"total_usages"`
	AvailableBalance decimal.Decimal `json:"available_balance"`
}

// AccountingRecordType distinguishes Position and Usage entries in wallet accounting history.
type AccountingRecordType string

const (
	AccountingRecordTypePosition AccountingRecordType = "position"
	AccountingRecordTypeUsage    AccountingRecordType = "usage"
)

// AccountingRecord represents a unified chronological Position or Usage entry.
type AccountingRecord struct {
	RecordType    AccountingRecordType `json:"record_type"`
	ID            string               `json:"id"`
	DomainID      string               `json:"domain_id"`
	WalletID      string               `json:"wallet_id"`
	CustomValueID string               `json:"custom_value_id"`
	Quantity      decimal.Decimal      `json:"quantity"`
	Settled       *bool                `json:"settled,omitempty"`
	SettledAt     *time.Time           `json:"settled_at,omitempty"`
	Reference     *TypedReference      `json:"reference,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
}
