package models

import "time"

// DomainStatus represents the lifecycle state of a Domain.
type DomainStatus string

const (
	DomainStatusActive   DomainStatus = "active"
	DomainStatusInactive DomainStatus = "inactive"
	DomainStatusInvalid  DomainStatus = "invalid"
	DomainStatusRetired  DomainStatus = "retired"
)

// Domain is the economic and operational boundary established by a CustomValue creator.
type Domain struct {
	ID                 string       `json:"id"`
	CreatorID          string       `json:"creator_id"`
	CustomValueID      string       `json:"custom_value_id"`
	Name               string       `json:"name"`
	Description        string       `json:"description"`
	Status             DomainStatus `json:"status"`
	InvalidationReason string       `json:"invalidation_reason,omitempty"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
	RetiredAt          *time.Time   `json:"retired_at,omitempty"`
}
