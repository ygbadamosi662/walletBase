package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterDomainRoutes registers authenticated Domain routes (POST-only).
func RegisterDomainRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewDomainHandler(svcs.Domain)

	protected.Post("/domains/create", h.Create)
	protected.Post("/domains/get", h.Get)
	protected.Post("/domains/list", h.List)
	protected.Post("/domains/update", h.Update)
	protected.Post("/domains/deactivate", h.Deactivate)
	protected.Post("/domains/reactivate", h.Reactivate)
	protected.Post("/domains/retire", h.Retire)
}
