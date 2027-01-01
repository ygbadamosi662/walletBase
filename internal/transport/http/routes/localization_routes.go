package routes

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services"
	"wallet-base/internal/transport/http/handlers"
)

// RegisterLocalizationRoutes registers authenticated Localization routes (POST-only).
func RegisterLocalizationRoutes(protected fiber.Router, svcs *services.Container) {
	h := handlers.NewLocalizationHandler(svcs.Localization)

	// Onboards
	protected.Post("/localization/onboards/create", h.CreateOnboard)
	protected.Post("/localization/onboards/get", h.GetOnboard)
	protected.Post("/localization/onboards/list", h.ListOnboards)
	protected.Post("/localization/onboards/members/add", h.AddOnboardMember)
	protected.Post("/localization/onboards/members/bulk-add", h.BulkAddOnboardMembers)
	protected.Post("/localization/onboards/members/remove", h.RemoveOnboardMember)
	protected.Post("/localization/onboards/members/bulk-remove", h.BulkRemoveOnboardMembers)
	protected.Post("/localization/onboards/members/list", h.ListOnboardMembers)

	// Integrations & lifecycle
	protected.Post("/localization/integrations/create", h.ProposeIntegration)
	protected.Post("/localization/integrations/get", h.GetIntegration)
	protected.Post("/localization/integrations/list", h.ListIntegrations)
	protected.Post("/localization/integrations/accept", h.AcceptIntegration)
	protected.Post("/localization/integrations/amendments/propose", h.ProposeAmendment)
	protected.Post("/localization/integrations/amendments/accept", h.AcceptAmendment)
	protected.Post("/localization/integrations/amendments/reject", h.RejectAmendment)
	protected.Post("/localization/integrations/directions/update", h.ChangeDirections)
	protected.Post("/localization/integrations/onboard/update", h.ReplaceOnboard)
	protected.Post("/localization/integrations/suspend", h.Suspend)
	protected.Post("/localization/integrations/reactivate", h.Reactivate)
	protected.Post("/localization/integrations/termination/propose", h.ProposeTermination)
	protected.Post("/localization/integrations/termination/accept", h.AcceptTermination)
	protected.Post("/localization/integrations/complete", h.Complete)

	// Integrated wallets & purchasing
	protected.Post("/localization/integrated-wallets/get-or-create", h.GetOrCreateIntegratedWallet)
	protected.Post("/localization/purchasing-config/get", h.GetPurchasingConfig)
	protected.Post("/localization/purchasing-config/update", h.UpsertPurchasingConfig)
	protected.Post("/localization/postpaid-obligations/get", h.GetPostpaidObligationSummary)
	protected.Post("/localization/positions/purchase", h.PurchasePosition)
}
