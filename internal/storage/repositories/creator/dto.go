package creator

import "wallet-base/internal/models"

// SaveCreatorDTO carries fields for creating or updating a Creator.
type SaveCreatorDTO struct {
	ID     string               `json:"id"`
	Name   string               `json:"name"`
	Status models.CreatorStatus `json:"status"`
}

// CreatorFilter defines filtering and pagination for listing Creators.
type CreatorFilter struct {
	Status *models.CreatorStatus `json:"status"`
	Page   int                   `json:"page"`
	Size   int                   `json:"size"`
}
