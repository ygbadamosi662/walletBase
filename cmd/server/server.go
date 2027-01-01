package main

import (
	"context"
	"log"

	"wallet-base/internal/config"
	"wallet-base/internal/lib"
	appLogger "wallet-base/internal/logger"
	"wallet-base/internal/services"
	"wallet-base/internal/storage"
	httpTransport "wallet-base/internal/transport/http"
)

func main() {
	log.Println("[INIT] Initializing WalletBase...")

	logFile, err := appLogger.SetupLogger()
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize logger: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[FATAL] Failed to load configuration: %v", err)
	}

	driver, err := storage.GetActiveStorageDriver()
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize storage: %v", err)
	}

	svcs, err := services.NewContainer(context.Background(), driver, cfg)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize services: %v", err)
	}

	httpCfg := httpTransport.DefaultConfig()
	if cfg.HTTPPort != "" {
		httpCfg.Port = cfg.HTTPPort
	}
	app, err := httpTransport.Setup(httpCfg, svcs)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize HTTP server: %v", err)
	}

	serverCfg := lib.ServerConfig{
		HTTPAddr: ":" + httpCfg.Port,
		OnShutdown: func() {
			log.Println("[WORKERS] Stopping background workers...")
			svcs.Shutdown()
			log.Println("[WORKERS] Background workers stopped.")
		},
	}
	if err := lib.Boot(app, serverCfg, logFile, driver); err != nil {
		log.Fatalf("[FATAL] Server exited with error: %v", err)
	}
}
