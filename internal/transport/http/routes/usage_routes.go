package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterUsageRoutes registers authenticated Usage routes (POST-only).
func RegisterUsageRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewUsageHandler(svcs.Usage)

	protected.Post("/usages/create", h.Create)
	protected.Post("/usages/get", h.Get)
	protected.Post("/usages/list", h.List)
}
