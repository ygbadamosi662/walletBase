package repositories

import (
	"context"
	"fmt"

	"wallet-base/internal/storage"
	"wallet-base/internal/storage/dbs"
)

// DriverTxManager implements TxManager by dispatching to the active storage driver.
type DriverTxManager struct {
	driver *storage.Driver
}

// NewTxManager creates a TxManager backed by the active storage driver.
func NewTxManager(driver *storage.Driver) (*DriverTxManager, error) {
	if driver == nil {
		return nil, fmt.Errorf("storage driver is required")
	}
	return &DriverTxManager{driver: driver}, nil
}

// RunInTx executes fn inside a transaction on the active storage backend.
func (m *DriverTxManager) RunInTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	switch m.driver.Active {
	case storage.DriverPostgres:
		if m.driver.Postgres == nil {
			return fmt.Errorf("postgres pool is not initialized")
		}
		return dbs.WithPostgresTxContext(ctx, m.driver.Postgres, fn)
	default:
		return storage.NewUnsupportedDriverError(m.driver.Active, "RunInTx")
	}
}
