package conversion

import (
	"context"
	"fmt"

	"wallet-base/internal/models"
	"wallet-base/internal/storage"
	"wallet-base/internal/storage/repositories"
)

var _ ConversionStore = (*ConversionRepository)(nil)

// ConversionRepository dispatches ConversionStore calls to the active storage driver.
type ConversionRepository struct {
	driver *storage.Driver
}

// NewConversionRepository creates a new ConversionRepository.
func NewConversionRepository(driver *storage.Driver) (*ConversionRepository, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &ConversionRepository{driver: driver}, nil
}

func (r *ConversionRepository) Save(ctx context.Context, dto SaveConversionDTO) (*models.Conversion, error) {
	return r.SaveWithTrials(ctx, dto, nil)
}

func (r *ConversionRepository) SaveWithTrials(ctx context.Context, conv SaveConversionDTO, trials []SaveTrialDTO) (*models.Conversion, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.saveWithTrialsPostgres(ctx, conv, trials)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SaveWithTrials")
	}
}

func (r *ConversionRepository) FindByID(ctx context.Context, id string) (*models.Conversion, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByIDPostgres(ctx, id)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByID")
	}
}

func (r *ConversionRepository) FindByFilter(ctx context.Context, filter ConversionFilter) (*repositories.PaginationDTO[*models.Conversion], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindByFilter")
	}
}

func (r *ConversionRepository) Update(context.Context, SaveConversionDTO) error {
	return fmt.Errorf("conversions are immutable")
}

func (r *ConversionRepository) Delete(context.Context, string) error {
	return fmt.Errorf("conversions are immutable")
}

func (r *ConversionRepository) FindTrialsByConversionID(ctx context.Context, conversionID string) ([]models.ConversionProviderTrial, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findTrialsByConversionIDPostgres(ctx, conversionID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindTrialsByConversionID")
	}
}

func (r *ConversionRepository) FindTrialsByFilter(ctx context.Context, filter TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findTrialsByFilterPostgres(ctx, filter)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindTrialsByFilter")
	}
}

func (r *ConversionRepository) GetProviderPerformance(ctx context.Context, providerCode string) ([]models.ProviderPerformance, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getProviderPerformancePostgres(ctx, providerCode)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "GetProviderPerformance")
	}
}

func (r *ConversionRepository) UpsertProvider(ctx context.Context, dto SaveProviderDTO) (*models.ConversionProvider, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.upsertProviderPostgres(ctx, dto)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "UpsertProvider")
	}
}

func (r *ConversionRepository) FindProviderByCode(ctx context.Context, code string) (*models.ConversionProvider, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.findProviderByCodePostgres(ctx, code)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "FindProviderByCode")
	}
}

func (r *ConversionRepository) ListProviders(ctx context.Context, supportedOnly bool) ([]models.ConversionProvider, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.listProvidersPostgres(ctx, supportedOnly)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "ListProviders")
	}
}

func (r *ConversionRepository) SetProviderSupported(ctx context.Context, code string, supported bool) (*models.ConversionProvider, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.setProviderSupportedPostgres(ctx, code, supported)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "SetProviderSupported")
	}
}

func (r *ConversionRepository) GetPlatformPreferences(ctx context.Context) ([]string, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getPlatformPreferencesPostgres(ctx)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "GetPlatformPreferences")
	}
}

func (r *ConversionRepository) ReplacePlatformPreferences(ctx context.Context, providerCodes []string) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.replacePlatformPreferencesPostgres(ctx, providerCodes)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "ReplacePlatformPreferences")
	}
}

func (r *ConversionRepository) GetDomainPreferences(ctx context.Context, domainID string) ([]string, error) {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.getDomainPreferencesPostgres(ctx, domainID)
	default:
		return nil, storage.NewUnsupportedDriverError(r.driver.Active, "GetDomainPreferences")
	}
}

func (r *ConversionRepository) ReplaceDomainPreferences(ctx context.Context, domainID string, providerCodes []string) error {
	switch r.driver.Active {
	case storage.DriverPostgres:
		return r.replaceDomainPreferencesPostgres(ctx, domainID, providerCodes)
	default:
		return storage.NewUnsupportedDriverError(r.driver.Active, "ReplaceDomainPreferences")
	}
}
