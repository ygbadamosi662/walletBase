package usage

import (
	"context"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// UsageStore defines persistence operations for Usages and unified accounting history.
type UsageStore interface {
	repositories.BaseRepo[
		string,
		SaveUsageDTO,
		UsageFilter,
		*models.Usage,
	]

	SumByWallet(ctx context.Context, walletID string) (decimal.Decimal, error)
	FindAccountingHistory(ctx context.Context, filter AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error)
}
