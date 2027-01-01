package localization

import (
	"context"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// LocalizationStore defines persistence operations for Localization integrations,
// onboards, amendments, purchasing configurations, and purchase records.
type LocalizationStore interface {
	repositories.BaseRepo[
		string,
		SaveIntegrationDTO,
		IntegrationFilter,
		*models.LocalizationIntegration,
	]

	UpdateIntegration(ctx context.Context, integ *models.LocalizationIntegration) (*models.LocalizationIntegration, error)
	LockIntegrationForUpdate(ctx context.Context, id string) (*models.LocalizationIntegration, error)

	SaveAmendment(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error)
	FindAmendmentByID(ctx context.Context, id string) (*models.LocalizationAmendment, error)
	UpdateAmendment(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error)

	SaveOnboard(ctx context.Context, ob *models.LocalizationOnboard) (*models.LocalizationOnboard, error)
	FindOnboardByID(ctx context.Context, id string) (*models.LocalizationOnboard, error)
	ListOnboardsByDomain(ctx context.Context, domainID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboard], error)
	AddOnboardMember(ctx context.Context, m *models.LocalizationOnboardMember) (*models.LocalizationOnboardMember, error)
	RemoveOnboardMember(ctx context.Context, onboardID, walletID string) error
	IsWalletMemberOfOnboard(ctx context.Context, onboardID, walletID string) (bool, error)
	IsHolderMemberOfOnboard(ctx context.Context, onboardID, holderID string) (bool, error)
	ListOnboardMembers(ctx context.Context, onboardID, holderID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboardMember], error)

	UpsertPurchasingConfig(ctx context.Context, cfg *models.LocalizationPurchasingConfig) (*models.LocalizationPurchasingConfig, error)
	FindPurchasingConfig(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationPurchasingConfig, error)
	SavePurchase(ctx context.Context, p *models.LocalizationPurchase) (*models.LocalizationPurchase, error)
	GetOutstandingPostpaidAmount(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (decimal.Decimal, error)
	HasUnsettledPostpaidPurchases(ctx context.Context, integrationID string) (bool, error)
}
