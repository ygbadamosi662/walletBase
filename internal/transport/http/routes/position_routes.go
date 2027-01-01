package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterPositionRoutes registers authenticated Position routes (POST-only).
func RegisterPositionRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewPositionHandler(svcs.Position)

	protected.Post("/positions/create", h.Create)
	protected.Post("/positions/get", h.Get)
	protected.Post("/positions/list", h.List)
	protected.Post("/positions/unsettled/list", h.ListUnsettled)
	protected.Post("/positions/settle", h.Settle)
	protected.Post("/positions/bulk-settle", h.BulkSettle)
}
