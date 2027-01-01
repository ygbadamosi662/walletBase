package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterWalletRoutes registers authenticated Wallet routes (POST-only).
func RegisterWalletRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewWalletHandler(svcs.Wallet)

	protected.Post("/wallets/create", h.Create)
	protected.Post("/wallets/get", h.Get)
	protected.Post("/wallets/list", h.List)
	protected.Post("/wallets/activate", h.Activate)
	protected.Post("/wallets/deactivate", h.Deactivate)
	protected.Post("/wallets/close", h.Close)
	protected.Post("/wallets/balance/get", h.GetBalance)
	protected.Post("/wallets/accounting/list", h.GetAccountingHistory)
}
