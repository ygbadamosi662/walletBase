package localization

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ LocalizationStore = (*LocalizationRepository)(nil)

// LocalizationRepository dispatches LocalizationStore calls to the active storage driver.
type LocalizationRepository struct {
	driver *storage.Driver
}

// NewLocalizationRepository creates a new LocalizationRepository.
func NewLocalizationRepository(driver *storage.Driver) (*LocalizationRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &LocalizationRepository{driver: driver}, nil
}

func (r *LocalizationRepository) Save(ctx context.Context, dto SaveIntegrationDTO) (*models.LocalizationIntegration, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveIntegrationPostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "Save")
	}
}

func (r *LocalizationRepository) FindByID(ctx context.Context, id string) (*models.LocalizationIntegration, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findIntegrationByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *LocalizationRepository) FindByFilter(ctx context.Context, filter IntegrationFilter) (*repositories.PaginationDTO[*models.LocalizationIntegration], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findIntegrationsByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *LocalizationRepository) Update(context.Context, SaveIntegrationDTO) error {
	return fmt.Errorf("use UpdateIntegration")
}

func (r *LocalizationRepository) Delete(context.Context, string) error {
	return fmt.Errorf("localization integrations cannot be deleted")
}

func (r *LocalizationRepository) UpdateIntegration(ctx context.Context, integ *models.LocalizationIntegration) (*models.LocalizationIntegration, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateIntegrationPostgres(ctx, integ)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateIntegration")
	}
}

func (r *LocalizationRepository) LockIntegrationForUpdate(ctx context.Context, id string) (*models.LocalizationIntegration, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.lockIntegrationForUpdatePostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "LockIntegrationForUpdate")
	}
}

func (r *LocalizationRepository) SaveAmendment(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveAmendmentPostgres(ctx, am)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveAmendment")
	}
}

func (r *LocalizationRepository) FindAmendmentByID(ctx context.Context, id string) (*models.LocalizationAmendment, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findAmendmentByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindAmendmentByID")
	}
}

func (r *LocalizationRepository) UpdateAmendment(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.updateAmendmentPostgres(ctx, am)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpdateAmendment")
	}
}

func (r *LocalizationRepository) SaveOnboard(ctx context.Context, ob *models.LocalizationOnboard) (*models.LocalizationOnboard, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveOnboardPostgres(ctx, ob)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveOnboard")
	}
}

func (r *LocalizationRepository) FindOnboardByID(ctx context.Context, id string) (*models.LocalizationOnboard, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findOnboardByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindOnboardByID")
	}
}

func (r *LocalizationRepository) ListOnboardsByDomain(ctx context.Context, domainID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboard], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listOnboardsByDomainPostgres(ctx, domainID, page, size)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListOnboardsByDomain")
	}
}

func (r *LocalizationRepository) AddOnboardMember(ctx context.Context, m *models.LocalizationOnboardMember) (*models.LocalizationOnboardMember, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.addOnboardMemberPostgres(ctx, m)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "AddOnboardMember")
	}
}

func (r *LocalizationRepository) RemoveOnboardMember(ctx context.Context, onboardID, walletID string) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.removeOnboardMemberPostgres(ctx, onboardID, walletID)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "RemoveOnboardMember")
	}
}

func (r *LocalizationRepository) IsWalletMemberOfOnboard(ctx context.Context, onboardID, walletID string) (bool, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.isWalletMemberOfOnboardPostgres(ctx, onboardID, walletID)
	default:
		return false, storage.NewUnsupportedDriverError(r.driver.Active, "IsWalletMemberOfOnboard")
	}
}

func (r *LocalizationRepository) IsHolderMemberOfOnboard(ctx context.Context, onboardID, holderID string) (bool, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.isHolderMemberOfOnboardPostgres(ctx, onboardID, holderID)
	default:
		return false, storage.NewUnsupportedDriverError(r.driver.Active, "IsHolderMemberOfOnboard")
	}
}

func (r *LocalizationRepository) ListOnboardMembers(ctx context.Context, onboardID, holderID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboardMember], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listOnboardMembersPostgres(ctx, onboardID, holderID, page, size)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListOnboardMembers")
	}
}

func (r *LocalizationRepository) UpsertPurchasingConfig(ctx context.Context, cfg *models.LocalizationPurchasingConfig) (*models.LocalizationPurchasingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.upsertPurchasingConfigPostgres(ctx, cfg)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpsertPurchasingConfig")
	}
}

func (r *LocalizationRepository) FindPurchasingConfig(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationPurchasingConfig, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findPurchasingConfigPostgres(ctx, integrationID, purchasingDomainID, sellingDomainID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindPurchasingConfig")
	}
}

func (r *LocalizationRepository) SavePurchase(ctx context.Context, p *models.LocalizationPurchase) (*models.LocalizationPurchase, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.savePurchasePostgres(ctx, p)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SavePurchase")
	}
}

func (r *LocalizationRepository) GetOutstandingPostpaidAmount(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (decimal.Decimal, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getOutstandingPostpaidAmountPostgres(ctx, integrationID, purchasingDomainID, sellingDomainID)
	default:
		return decimal.Zero, storage.NewUnsupportedDriverError(r.driver.Active, "GetOutstandingPostpaidAmount")
	}
}

func (r *LocalizationRepository) HasUnsettledPostpaidPurchases(ctx context.Context, integrationID string) (bool, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.hasUnsettledPostpaidPurchasesPostgres(ctx, integrationID)
	default:
		return false, storage.NewUnsupportedDriverError(r.driver.Active, "HasUnsettledPostpaidPurchases")
	}
}
