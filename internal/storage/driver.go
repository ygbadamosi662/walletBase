package storage

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"wallet-base/internal/storage/dbs"
)

// StorageDriver identifies the active storage backend.
type StorageDriver string

const (
	DriverPostgres StorageDriver = "postgres"
	DriverMongo    StorageDriver = "mongo"
	DriverMemory   StorageDriver = "memory"
)

type UnsupportedDriverError struct {
	Driver    StorageDriver
	Operation string
}

func (e *UnsupportedDriverError) Error() string {
	return fmt.Sprintf("storage driver '%s' is unsupported or not configured for operation '%s'", e.Driver, e.Operation)
}

// NewUnsupportedDriverError builds a descriptive error for invalid storage driver routings.
func NewUnsupportedDriverError(driver StorageDriver, operation string) error {
	return &UnsupportedDriverError{
		Driver:    driver,
		Operation: operation,
	}
}

// Driver holds the active storage backend and its initialized client.
type Driver struct {
	Active   StorageDriver
	Postgres *pgxpool.Pool
}

var ActiveDriver *Driver

func initActiveStorageDriver() (*Driver, error) {
	active := strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE_DRIVER")))
	if active == "" {
		active = string(DriverPostgres)
	}

	driver := &Driver{
		Active: StorageDriver(active),
	}

	switch driver.Active {
	case DriverPostgres:
		pool, err := dbs.InitPostgresPool(
			context.Background(),
			dbs.NewPostgresConfigFromEnv(),
		)
		if err != nil {
			return nil, fmt.Errorf("initialize PostgreSQL: %w", err)
		}
		driver.Postgres = pool
	case DriverMongo:
		return nil, NewUnsupportedDriverError(driver.Active, "start up")
	case DriverMemory:
		return nil, NewUnsupportedDriverError(driver.Active, "start up")
	default:
		return nil, NewUnsupportedDriverError(driver.Active, "start up")
	}

	ActiveDriver = driver
	return driver, nil
}

// GetActiveStorageDriver resolves and initializes the configured storage backend.
func GetActiveStorageDriver() (*Driver, error) {
	if ActiveDriver != nil {
		return ActiveDriver, nil
	}
	return initActiveStorageDriver()
}

// Close releases resources held by the active storage backend.
func (d *Driver) Close() error {
	if d == nil {
		return nil
	}

	switch d.Active {
	case DriverPostgres:
		if d.Postgres != nil {
			d.Postgres.Close()
		}
	case DriverMongo:
		return NewUnsupportedDriverError(d.Active, "close")
	}
	return nil
}
