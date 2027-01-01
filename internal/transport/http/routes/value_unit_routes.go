package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterAdminValueUnitRoutes registers platform-admin routes for managing ValueUnits (POST-only).
func RegisterAdminValueUnitRoutes(admin fiber.Router, svcs *services.Container) {
	h := handlers.NewValueUnitHandler(svcs.ValueUnit)

	admin.Post("/value-units/create", h.Create)
	admin.Post("/value-units/activate", h.Activate)
	admin.Post("/value-units/deactivate", h.Deactivate)
	admin.Post("/value-units/retire", h.Retire)
}

// RegisterValueUnitRoutes registers authenticated read routes for recognised ValueUnits (POST-only).
func RegisterValueUnitRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewValueUnitHandler(svcs.ValueUnit)

	protected.Post("/value-units/get", h.Get)
	protected.Post("/value-units/list", h.List)
}
