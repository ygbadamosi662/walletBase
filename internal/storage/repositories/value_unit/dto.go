package value_unit

import "wallet-base/internal/models"

// SaveValueUnitDTO carries fields for creating or updating a ValueUnit.
type SaveValueUnitDTO struct {
	ID       string                   `json:"id"`
	Code     string                   `json:"code"`
	Name     string                   `json:"name"`
	Category models.ValueUnitCategory `json:"category"`
	Symbol   string                   `json:"symbol"`
	Decimals int                      `json:"decimals"`
	Status   models.ValueUnitStatus   `json:"status"`
}

// ValueUnitFilter defines filtering and pagination for listing ValueUnits.
type ValueUnitFilter struct {
	Category *models.ValueUnitCategory `json:"category"`
	Status   *models.ValueUnitStatus   `json:"status"`
	Page     int                       `json:"page"`
	Size     int                       `json:"size"`
}
