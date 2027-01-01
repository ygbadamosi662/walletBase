package models

import "time"

// WalletOwnerType distinguishes individual-owned and domain-owned wallets.
type WalletOwnerType string

const (
	WalletOwnerTypeIndividual WalletOwnerType = "individual"
	WalletOwnerTypeDomain     WalletOwnerType = "domain"
)

// IsValid returns true when the owner type is recognised.
func (t WalletOwnerType) IsValid() bool {
	return t == WalletOwnerTypeIndividual || t == WalletOwnerTypeDomain
}

// WalletStatus represents the lifecycle state of a Wallet.
type WalletStatus string

const (
	WalletStatusActive   WalletStatus = "active"
	WalletStatusInactive WalletStatus = "inactive"
	WalletStatusClosed   WalletStatus = "closed"
)

// Wallet represents an individual or domain-owned account within a Domain.
type Wallet struct {
	ID        string          `json:"id"`
	DomainID  string          `json:"domain_id"`
	OwnerType WalletOwnerType `json:"owner_type"`
	OwnerID   string          `json:"owner_id"`
	Status    WalletStatus    `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	ClosedAt  *time.Time      `json:"closed_at,omitempty"`
}
