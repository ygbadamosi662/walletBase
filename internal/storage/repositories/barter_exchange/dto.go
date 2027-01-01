package barter_exchange

import "wallet-base/internal/models"

// ExchangeFilter defines filtering and pagination for listing BarterExchanges.
type ExchangeFilter struct {
	DomainID              string                       `json:"domain_id"`
	RequestingDomainID    string                       `json:"requesting_domain_id"`
	PurchasingDomainID    string                       `json:"purchasing_domain_id"`
	IntegrationID         string                       `json:"integration_id"`
	ParticipatingHolderID string                       `json:"participating_holder_id"`
	Status                *models.BarterExchangeStatus `json:"status"`
	DueCallInOnly         bool                         `json:"due_call_in_only"`
	Page                  int                          `json:"page"`
	Size                  int                          `json:"size"`
}
