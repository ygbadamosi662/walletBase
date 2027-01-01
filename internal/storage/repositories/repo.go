package repositories

import "context"

// Saver defines the contract for persisting a DTO as a model.
type Saver[DTO any, Model any] interface {
	Save(ctx context.Context, dto DTO) (Model, error)
}

// FinderByID defines the contract for retrieving a model by its identifier.
type FinderByID[ID comparable, Model any] interface {
	FindByID(ctx context.Context, id ID) (Model, error)
}

// PaginationMeta holds paging metadata for list queries.
type PaginationMeta struct {
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	Page       int   `json:"page"`
	Size       int   `json:"size"`
}

// PaginationDTO wraps a slice of models with their pagination metadata.
type PaginationDTO[Model any] struct {
	Items []Model        `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

// FinderByFilter defines the contract for retrieving models matching a filter with pagination.
type FinderByFilter[Filter any, Model any] interface {
	FindByFilter(ctx context.Context, filter Filter) (*PaginationDTO[Model], error)
}

// Updater defines the contract for updating a model.
type Updater[DTO any] interface {
	Update(ctx context.Context, dto DTO) error
}

// Deleter defines the contract for deleting a model by its identifier.
type Deleter[ID comparable] interface {
	Delete(ctx context.Context, id ID) error
}

// BaseRepo composes the fundamental repository operations.
type BaseRepo[ID comparable, DTO any, Filter any, Model any] interface {
	Saver[DTO, Model]
	FinderByID[ID, Model]
	FinderByFilter[Filter, Model]
	Updater[DTO]
	Deleter[ID]
}

// TxManager executes a unit of work inside a single transaction.
type TxManager interface {
	RunInTx(ctx context.Context, fn func(txCtx context.Context) error) error
}
