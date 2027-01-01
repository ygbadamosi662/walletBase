package usage

import (
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
)

// SaveUsageDTO carries fields for creating an immutable Usage record.
type SaveUsageDTO struct {
	ID            string                `json:"id"`
	DomainID      string                `json:"domain_id"`
	WalletID      string                `json:"wallet_id"`
	CustomValueID string                `json:"custom_value_id"`
	Quantity      decimal.Decimal       `json:"quantity"`
	Reference     models.TypedReference `json:"reference"`
}

// UsageFilter defines filtering and pagination for querying Usage records.
type UsageFilter struct {
	DomainID      string `json:"domain_id"`
	WalletID      string `json:"wallet_id"`
	ReferenceType string `json:"reference_type"`
	ReferenceID   string `json:"reference_id"`
	Page          int    `json:"page"`
	Size          int    `json:"size"`
}

// AccountingFilter defines filtering and pagination for unified Position+Usage history.
type AccountingFilter struct {
	DomainID      string                       `json:"domain_id"`
	WalletID      string                       `json:"wallet_id"`
	RecordType    *models.AccountingRecordType `json:"record_type"`
	ReferenceType string                       `json:"reference_type"`
	ReferenceID   string                       `json:"reference_id"`
	Page          int                          `json:"page"`
	Size          int                          `json:"size"`
}
