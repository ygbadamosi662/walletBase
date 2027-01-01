package http

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/middleware"
	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/routes"
)

func setupRouter(app *fiber.App, svcs *services.Container) {
	// Every WalletBase endpoint uses HTTP POST with JSON request body.
	app.Post("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok", "service": "wallet-base"})
	})

	apiV1 := app.Group("/api/v1")

	// Public creator onboarding (POST-only)
	routes.RegisterPublicCreatorRoutes(apiV1, svcs)

	// Platform administration routes (ValueUnit lifecycle & Conversion providers)
	adminGroup := apiV1.Group("/admin", middleware.RequireAdminAuth(svcs.Config.PlatformAdminKey))
	routes.RegisterAdminValueUnitRoutes(adminGroup, svcs)
	routes.RegisterAdminConversionRoutes(adminGroup, svcs)
	routes.RegisterAdminBarterExchangeRoutes(adminGroup, svcs)

	// Creator-authenticated routes (Bearer header or body access_token)
	protected := apiV1.Group("", middleware.RequireCreatorAuth(svcs.Creator))
	routes.RegisterCreatorRoutes(protected, svcs)
	routes.RegisterValueUnitRoutes(protected, svcs)
	routes.RegisterCustomValueRoutes(protected, svcs)
	routes.RegisterDomainRoutes(protected, svcs)
	routes.RegisterWalletRoutes(protected, svcs)
	routes.RegisterPositionRoutes(protected, svcs)
	routes.RegisterUsageRoutes(protected, svcs)
	routes.RegisterConversionRoutes(protected, svcs)
	routes.RegisterLocalizationRoutes(protected, svcs)
	routes.RegisterBarterExchangeRoutes(protected, svcs)
}
