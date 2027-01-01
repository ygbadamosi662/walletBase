package wallet

import (
	"context"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// WalletStore defines persistence operations for Wallets.
type WalletStore interface {
	repositories.BaseRepo[
		string,
		SaveWalletDTO,
		WalletFilter,
		*models.Wallet,
	]

	FindByOwner(ctx context.Context, domainID string, ownerType models.WalletOwnerType, ownerID string) (*models.Wallet, error)
	LockForUpdate(ctx context.Context, id string) (*models.Wallet, error)
	UpdateStatus(ctx context.Context, id string, status models.WalletStatus) (*models.Wallet, error)
	GetWalletBalance(ctx context.Context, walletID string) (decimal.Decimal, error)
	GetDomainAggregateBalance(ctx context.Context, domainID string) (decimal.Decimal, error)
}
