package position

import (
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
)

// SavePositionDTO carries fields for creating an immutable Position.
type SavePositionDTO struct {
	ID            string                 `json:"id"`
	DomainID      string                 `json:"domain_id"`
	WalletID      string                 `json:"wallet_id"`
	CustomValueID string                 `json:"custom_value_id"`
	Quantity      decimal.Decimal        `json:"quantity"`
	Reference     *models.TypedReference `json:"reference,omitempty"`
}

// PositionFilter defines filtering and pagination for querying Positions.
type PositionFilter struct {
	DomainID      string `json:"domain_id"`
	WalletID      string `json:"wallet_id"`
	WalletIDs     []string `json:"wallet_ids"`
	Settled       *bool  `json:"settled"`
	ReferenceType string `json:"reference_type"`
	ReferenceID   string `json:"reference_id"`
	Page          int    `json:"page"`
	Size          int    `json:"size"`
}
