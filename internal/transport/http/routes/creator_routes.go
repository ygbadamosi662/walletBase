package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterPublicCreatorRoutes registers unauthenticated creator onboarding routes (POST-only).
func RegisterPublicCreatorRoutes(router fiber.Router, svcs *services.Container) {
	h := handlers.NewCreatorHandler(svcs.Creator)
	router.Post("/creators/create", h.Create)
}

// RegisterCreatorRoutes registers authenticated creator and credential management routes (POST-only).
func RegisterCreatorRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewCreatorHandler(svcs.Creator)

	protected.Post("/creators/get", h.Get)
	protected.Post("/creators/credentials/list", h.ListCredentials)
	protected.Post("/creators/credentials/issue", h.IssueCredential)
	protected.Post("/creators/credentials/rotate", h.RotateCredential)
	protected.Post("/creators/credentials/revoke", h.RevokeCredential)
}
