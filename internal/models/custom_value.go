package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// CustomValueStatus represents the lifecycle state of a CustomValue.
type CustomValueStatus string

const (
	CustomValueStatusActive   CustomValueStatus = "active"
	CustomValueStatusInactive CustomValueStatus = "inactive"
	CustomValueStatusInvalid  CustomValueStatus = "invalid"
	CustomValueStatusRetired  CustomValueStatus = "retired"
)

// CustomValue is a user-created value unit with an immutable valuation contract
// backed by a recognised materialistic ValueUnit.
type CustomValue struct {
	ID                 string            `json:"id"`
	CreatorID          string            `json:"creator_id"`
	Code               string            `json:"code"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	BackingValueUnitID string            `json:"backing_value_unit_id"`
	BackingAmount      decimal.Decimal   `json:"backing_amount"`
	Status             CustomValueStatus `json:"status"`
	InvalidationReason string            `json:"invalidation_reason,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	RetiredAt          *time.Time        `json:"retired_at,omitempty"`
}
