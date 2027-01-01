package conversion

import (
	"context"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// ConversionStore defines persistence operations for Conversions, Trials, Providers, and Preferences.
type ConversionStore interface {
	repositories.BaseRepo[
		string,
		SaveConversionDTO,
		ConversionFilter,
		*models.Conversion,
	]

	SaveWithTrials(ctx context.Context, conv SaveConversionDTO, trials []SaveTrialDTO) (*models.Conversion, error)
	FindTrialsByConversionID(ctx context.Context, conversionID string) ([]models.ConversionProviderTrial, error)
	FindTrialsByFilter(ctx context.Context, filter TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error)
	GetProviderPerformance(ctx context.Context, providerCode string) ([]models.ProviderPerformance, error)

	UpsertProvider(ctx context.Context, dto SaveProviderDTO) (*models.ConversionProvider, error)
	FindProviderByCode(ctx context.Context, code string) (*models.ConversionProvider, error)
	ListProviders(ctx context.Context, supportedOnly bool) ([]models.ConversionProvider, error)
	SetProviderSupported(ctx context.Context, code string, supported bool) (*models.ConversionProvider, error)

	GetPlatformPreferences(ctx context.Context) ([]string, error)
	ReplacePlatformPreferences(ctx context.Context, providerCodes []string) error
	GetDomainPreferences(ctx context.Context, domainID string) ([]string, error)
	ReplaceDomainPreferences(ctx context.Context, domainID string, providerCodes []string) error
}
