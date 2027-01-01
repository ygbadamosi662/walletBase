package custom_value

import (
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
)

// SaveCustomValueDTO carries fields for creating or updating descriptive metadata of a CustomValue.
type SaveCustomValueDTO struct {
	ID                 string                   `json:"id"`
	CreatorID          string                   `json:"creator_id"`
	Code               string                   `json:"code"`
	Name               string                   `json:"name"`
	Description        string                   `json:"description"`
	BackingValueUnitID string                   `json:"backing_value_unit_id"`
	BackingAmount      decimal.Decimal          `json:"backing_amount"`
	Status             models.CustomValueStatus `json:"status"`
}

// CustomValueFilter defines filtering and pagination for listing CustomValues.
type CustomValueFilter struct {
	CreatorID string                    `json:"creator_id"`
	Status    *models.CustomValueStatus `json:"status"`
	Page      int                       `json:"page"`
	Size      int                       `json:"size"`
}
