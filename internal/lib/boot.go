package lib

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/storage"
)

// ServerConfig defines network addresses and shutdown hooks for WalletBase.
type ServerConfig struct {
	HTTPAddr   string
	OnShutdown func()
}

// Boot starts the Fiber HTTP server, listens for OS termination signals,
// and performs a graceful shutdown with compound error reporting.
func Boot(app *fiber.App, cfg ServerConfig, logFile *os.File, storageDriver *storage.Driver) error {
	errChan := make(chan error, 1)

	go func() {
		log.Printf("[HTTP] Fiber server listening on %s", cfg.HTTPAddr)
		if err := app.Listen(cfg.HTTPAddr); err != nil {
			errChan <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	var bootErr error
	select {
	case err := <-errChan:
		bootErr = err
		log.Printf("[BOOT] Server exited with error: %v", err)
	case sig := <-shutdownSig:
		log.Printf("[BOOT] Received shutdown signal %v, shutting down...", sig)
	}

	if cfg.OnShutdown != nil {
		cfg.OnShutdown()
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var errs []error
	if bootErr != nil {
		errs = append(errs, bootErr)
	}
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		errs = append(errs, fmt.Errorf("HTTP shutdown: %w", err))
	}
	if err := storageDriver.Close(); err != nil {
		errs = append(errs, fmt.Errorf("storage close: %w", err))
	}
	if logFile != nil {
		if err := logFile.Close(); err != nil {
			errs = append(errs, fmt.Errorf("log file close: %w", err))
		}
	}

	return errors.Join(errs...)
}
