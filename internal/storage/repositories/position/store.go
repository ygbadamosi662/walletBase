package position

import (
	"context"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// PositionStore defines persistence operations for Positions.
type PositionStore interface {
	repositories.BaseRepo[
		string,
		SavePositionDTO,
		PositionFilter,
		*models.Position,
	]

	MarkSettled(ctx context.Context, id string) (*models.Position, bool, error)
	FindAllByFilter(ctx context.Context, filter PositionFilter) ([]*models.Position, error)
	SumByWallet(ctx context.Context, walletID string) (decimal.Decimal, error)
}
