package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for WalletBase.
type Config struct {
	AppEnv           string
	HTTPPort         string
	PlatformAdminKey string
}

// Load reads configuration from .env (if present) and environment variables.
func Load() (Config, error) {
	_ = godotenv.Load(".env")

	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if appEnv == "" {
		appEnv = "development"
	}

	httpPort := strings.TrimSpace(os.Getenv("HTTP_PORT"))
	if httpPort == "" {
		httpPort = "8081"
	}

	adminKey := strings.TrimSpace(os.Getenv("PLATFORM_ADMIN_KEY"))
	if appEnv == "production" && adminKey == "" {
		return Config{}, fmt.Errorf("PLATFORM_ADMIN_KEY is required when APP_ENV=production")
	}

	return Config{
		AppEnv:           appEnv,
		HTTPPort:         httpPort,
		PlatformAdminKey: adminKey,
	}, nil
}
