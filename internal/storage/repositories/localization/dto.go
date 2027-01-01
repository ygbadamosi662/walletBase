package localization

import "wallet-base/internal/models"

// SaveIntegrationDTO carries fields for creating a LocalizationIntegration.
type SaveIntegrationDTO struct {
	ID          string                    `json:"id"`
	DomainAID   string                    `json:"domain_a_id"`
	DomainBID   string                    `json:"domain_b_id"`
	OnboardID   string                    `json:"onboard_id"`
	AllowAToB   bool                      `json:"allow_a_to_b"`
	AllowBToA   bool                      `json:"allow_b_to_a"`
	Terms       models.IntegrationTerms   `json:"terms"`
	Status      models.LocalizationStatus `json:"status"`
	AcceptedByA bool                      `json:"accepted_by_a"`
	AcceptedByB bool                      `json:"accepted_by_b"`
}

// IntegrationFilter defines filtering and pagination for listing LocalizationIntegrations.
type IntegrationFilter struct {
	DomainID string                     `json:"domain_id"`
	Status   *models.LocalizationStatus `json:"status"`
	Page     int                        `json:"page"`
	Size     int                        `json:"size"`
}
