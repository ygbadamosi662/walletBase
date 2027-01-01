package wallet

import (
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
)

// SaveWalletDTO carries fields for creating a Wallet.
type SaveWalletDTO struct {
	ID        string                 `json:"id"`
	DomainID  string                 `json:"domain_id"`
	OwnerType models.WalletOwnerType `json:"owner_type"`
	OwnerID   string                 `json:"owner_id"`
	Status    models.WalletStatus    `json:"status"`
}

// WalletFilter defines expressive filtering and pagination for listing Wallets.
type WalletFilter struct {
	DomainID      string                  `json:"domain_id"`
	OwnerType     *models.WalletOwnerType `json:"owner_type"`
	OwnerID       string                  `json:"owner_id"`
	OwnerIDs      []string                `json:"owner_ids"`
	Status        *models.WalletStatus    `json:"status"`
	MinBalance    *decimal.Decimal        `json:"min_balance"`
	MaxBalance    *decimal.Decimal        `json:"max_balance"`
	CreatedAfter  *time.Time              `json:"created_after"`
	CreatedBefore *time.Time              `json:"created_before"`
	UpdatedAfter  *time.Time              `json:"updated_after"`
	UpdatedBefore *time.Time              `json:"updated_before"`
	Page          int                     `json:"page"`
	Size          int                     `json:"size"`
}
