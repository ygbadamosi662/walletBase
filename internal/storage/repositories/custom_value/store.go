package custom_value

import (
	"context"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// CustomValueStore defines persistence operations for CustomValues.
type CustomValueStore interface {
	repositories.BaseRepo[
		string,
		SaveCustomValueDTO,
		CustomValueFilter,
		*models.CustomValue,
	]

	UpdateStatus(ctx context.Context, id string, status models.CustomValueStatus, reason string) (*models.CustomValue, error)
}
