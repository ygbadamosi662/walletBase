package http

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/middleware"
	"wallet-base/internal/services"
)

// Setup initializes the Fiber HTTP application, middlewares, and routes.
func Setup(_ Config, svcs *services.Container) (*fiber.App, error) {
	app := fiber.New(fiber.Config{
		AppName:      "WalletBase HTTP Gateway",
		ServerHeader: "wallet-base",
	})

	middleware.SetupMiddlewares(app)
	setupRouter(app, svcs)

	return app, nil
}
