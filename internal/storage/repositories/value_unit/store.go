package value_unit

import (
	"context"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// ValueUnitStore defines persistence operations for recognised materialistic ValueUnits.
type ValueUnitStore interface {
	repositories.BaseRepo[
		string,
		SaveValueUnitDTO,
		ValueUnitFilter,
		*models.ValueUnit,
	]

	FindByCode(ctx context.Context, code string) (*models.ValueUnit, error)
	UpdateStatus(ctx context.Context, id string, status models.ValueUnitStatus) (*models.ValueUnit, error)
}
