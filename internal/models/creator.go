package models

import "time"

// CreatorStatus represents the lifecycle state of a Creator.
type CreatorStatus string

const (
	CreatorStatusActive  CreatorStatus = "active"
	CreatorStatusDeleted CreatorStatus = "deleted"
)

// Creator represents an authenticated tenant/owner in WalletBase.
type Creator struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Status    CreatorStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	DeletedAt *time.Time    `json:"deleted_at,omitempty"`
}

// CreatorCredential represents an API key credential belonging to a Creator.
type CreatorCredential struct {
	ID         string     `json:"id"`
	CreatorID  string     `json:"creator_id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	KeyHash    string     `json:"-"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}
