package creator

import (
	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// CreatorStore defines persistence operations for Creators.
type CreatorStore interface {
	repositories.BaseRepo[
		string,
		SaveCreatorDTO,
		CreatorFilter,
		*models.Creator,
	]
}
