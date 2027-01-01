package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterCustomValueRoutes registers authenticated CustomValue routes (POST-only).
func RegisterCustomValueRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewCustomValueHandler(svcs.CustomValue)

	protected.Post("/custom-values/create", h.Create)
	protected.Post("/custom-values/get", h.Get)
	protected.Post("/custom-values/list", h.List)
	protected.Post("/custom-values/update", h.Update)
	protected.Post("/custom-values/deactivate", h.Deactivate)
	protected.Post("/custom-values/reactivate", h.Reactivate)
	protected.Post("/custom-values/invalidate", h.Invalidate)
	protected.Post("/custom-values/restore-validity", h.RestoreValidity)
	protected.Post("/custom-values/retire", h.Retire)
}
