package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterAdminConversionRoutes registers platform-admin routes for conversion providers and defaults (POST-only).
func RegisterAdminConversionRoutes(admin fiber.Router, svcs *services.Container) {
	h := handlers.NewConversionHandler(svcs.Conversion)

	admin.Post("/conversion/providers/upsert", h.UpsertProvider)
	admin.Post("/conversion/providers/support", h.SetProviderSupported)
	admin.Post("/conversion/platform-preferences/update", h.UpdatePlatformPreferences)
}

// RegisterConversionRoutes registers authenticated Conversion, trial, and preference routes (POST-only).
func RegisterConversionRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewConversionHandler(svcs.Conversion)

	protected.Post("/conversions/create", h.Convert)
	protected.Post("/conversions/get", h.Get)
	protected.Post("/conversions/list", h.List)
	protected.Post("/conversions/trials/list", h.GetTrials)

	protected.Post("/conversion/providers/list", h.ListProviders)
	protected.Post("/conversion/providers/trials/list", h.ListProviderTrials)
	protected.Post("/conversion/providers/performance/get", h.GetProviderPerformance)
	protected.Post("/conversion/platform-preferences/get", h.GetPlatformPreferences)

	protected.Post("/domains/conversion-preferences/get", h.GetDomainPreferences)
	protected.Post("/domains/conversion-preferences/update", h.UpdateDomainPreferences)
}
