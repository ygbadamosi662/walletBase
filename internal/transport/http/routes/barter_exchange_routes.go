package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterAdminBarterExchangeRoutes registers platform-admin routes for BarterExchange defaults (POST-only).
func RegisterAdminBarterExchangeRoutes(admin fiber.Router, svcs *services.Container) {
	h := handlers.NewBarterExchangeHandler(svcs.BarterExchange)

	admin.Post("/barter-exchanges/defaults/update", h.UpdatePlatformDefaults)
}

// RegisterBarterExchangeRoutes registers authenticated BarterExchange routes (POST-only).
func RegisterBarterExchangeRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewBarterExchangeHandler(svcs.BarterExchange)

	protected.Post("/barter-exchanges/initiate", h.Initiate)
	protected.Post("/barter-exchanges/get", h.Get)
	protected.Post("/barter-exchanges/list", h.List)
	protected.Post("/barter-exchanges/call-in", h.CallIn)
	protected.Post("/barter-exchanges/call-in/due/list", h.ListDueCallIns)
	protected.Post("/barter-exchanges/call-in/eligibility", h.GetCallInEligibility)
	protected.Post("/barter-exchanges/call-in/attempts/list", h.ListCallInAttempts)
	protected.Post("/barter-exchanges/cancel", h.Cancel)
	protected.Post("/barter-exchanges/preparation/status", h.GetPreparationStatus)
	protected.Post("/barter-exchanges/reservations/list", h.ListReservations)
	protected.Post("/barter-exchanges/obligations/list", h.ListObligations)

	protected.Post("/barter-exchanges/defaults/get", h.GetPlatformDefaults)
	protected.Post("/barter-exchanges/configs/wallet-balancing/get", h.GetWalletBalancingConfig)
	protected.Post("/barter-exchanges/configs/wallet-balancing/update", h.UpsertWalletBalancingConfig)
	protected.Post("/barter-exchanges/configs/position-purchasing/get", h.GetPositionPurchasingConfig)
	protected.Post("/barter-exchanges/configs/position-purchasing/update", h.UpsertPositionPurchasingConfig)
	protected.Post("/barter-exchanges/configs/auto-call-in/get", h.GetAutoCallInConfig)
	protected.Post("/barter-exchanges/configs/auto-call-in/update", h.UpsertAutoCallInConfig)
}
