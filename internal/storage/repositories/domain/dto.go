package domain

import "wallet-base/internal/models"

// SaveDomainDTO carries fields for creating or updating a Domain.
type SaveDomainDTO struct {
	ID            string              `json:"id"`
	CreatorID     string              `json:"creator_id"`
	CustomValueID string              `json:"custom_value_id"`
	Name          string              `json:"name"`
	Description   string              `json:"description"`
	Status        models.DomainStatus `json:"status"`
}

// DomainFilter defines filtering and pagination for listing Domains.
type DomainFilter struct {
	CreatorID string               `json:"creator_id"`
	Status    *models.DomainStatus `json:"status"`
	Page      int                  `json:"page"`
	Size      int                  `json:"size"`
}
