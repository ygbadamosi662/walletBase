package models

import "time"

// ValueUnitCategory identifies the class of a recognised materialistic value unit.
type ValueUnitCategory string

const (
	ValueUnitCategoryFiat      ValueUnitCategory = "fiat"
	ValueUnitCategoryCrypto    ValueUnitCategory = "crypto"
	ValueUnitCategoryCommodity ValueUnitCategory = "commodity"
	ValueUnitCategoryOther     ValueUnitCategory = "other"
)

// IsValid returns true when the category is recognised.
func (c ValueUnitCategory) IsValid() bool {
	switch c {
	case ValueUnitCategoryFiat, ValueUnitCategoryCrypto, ValueUnitCategoryCommodity, ValueUnitCategoryOther:
		return true
	default:
		return false
	}
}

// ValueUnitStatus represents the lifecycle state of a recognised materialistic value unit.
type ValueUnitStatus string

const (
	ValueUnitStatusActive   ValueUnitStatus = "active"
	ValueUnitStatusInactive ValueUnitStatus = "inactive"
	ValueUnitStatusRetired  ValueUnitStatus = "retired"
)

// ValueUnit represents a platform-recognised materialistic value unit (e.g., USD, NGN, BTC).
type ValueUnit struct {
	ID        string            `json:"id"`
	Code      string            `json:"code"`
	Name      string            `json:"name"`
	Category  ValueUnitCategory `json:"category"`
	Symbol    string            `json:"symbol"`
	Decimals  int               `json:"decimals"`
	Status    ValueUnitStatus   `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	RetiredAt *time.Time        `json:"retired_at,omitempty"`
}
