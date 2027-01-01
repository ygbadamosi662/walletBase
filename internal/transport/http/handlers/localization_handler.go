package handlers

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/localization"
)

// LocalizationHandler handles Localization integration, onboard, integrated wallet, and purchasing endpoints.
type LocalizationHandler struct {
	svc *localization.Service
}

// NewLocalizationHandler creates a new LocalizationHandler.
func NewLocalizationHandler(svc *localization.Service) *LocalizationHandler {
	return &LocalizationHandler{svc: svc}
}

// --- Onboards ---

func (h *LocalizationHandler) CreateOnboard(c *fiber.Ctx) error {
	var req struct {
		DomainID    string `json:"domain_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ob, err := h.svc.CreateOnboard(c.UserContext(), CreatorID(c), req.DomainID, req.Name, req.Description)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(ob)
}

func (h *LocalizationHandler) GetOnboard(c *fiber.Ctx) error {
	var req struct {
		OnboardID string `json:"onboard_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ob, err := h.svc.GetOnboard(c.UserContext(), CreatorID(c), req.OnboardID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ob)
}

func (h *LocalizationHandler) ListOnboards(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
		Page     int    `json:"page"`
		Size     int    `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.ListOnboards(c.UserContext(), CreatorID(c), req.DomainID, req.Page, req.Size)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *LocalizationHandler) AddOnboardMember(c *fiber.Ctx) error {
	var req struct {
		OnboardID string `json:"onboard_id"`
		WalletID  string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	added, err := h.svc.AddOnboardMembers(c.UserContext(), CreatorID(c), req.OnboardID, []string{req.WalletID})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": added})
}

func (h *LocalizationHandler) BulkAddOnboardMembers(c *fiber.Ctx) error {
	var req struct {
		OnboardID           string                            `json:"onboard_id"`
		WalletIDs           []string                          `json:"wallet_ids"`
		FilterActiveWallets bool                              `json:"filter_active_wallets"`
		Filter              *localization.OnboardWalletFilter `json:"filter"`
		OwnerIDs            []string                          `json:"owner_ids"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	var (
		added []models.LocalizationOnboardMember
		err   error
	)
	if req.Filter != nil {
		added, err = h.svc.BulkAddOnboardMembersByFilter(c.UserContext(), CreatorID(c), req.OnboardID, *req.Filter)
	} else if req.FilterActiveWallets || len(req.OwnerIDs) > 0 {
		added, err = h.svc.BulkAddOnboardMembersByFilter(c.UserContext(), CreatorID(c), req.OnboardID, localization.OnboardWalletFilter{
			OwnerIDs: req.OwnerIDs,
		})
	} else {
		added, err = h.svc.AddOnboardMembers(c.UserContext(), CreatorID(c), req.OnboardID, req.WalletIDs)
	}
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": added})
}

func (h *LocalizationHandler) RemoveOnboardMember(c *fiber.Ctx) error {
	var req struct {
		OnboardID string `json:"onboard_id"`
		WalletID  string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	if err := h.svc.RemoveOnboardMembers(c.UserContext(), CreatorID(c), req.OnboardID, []string{req.WalletID}); err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"removed": true})
}

func (h *LocalizationHandler) BulkRemoveOnboardMembers(c *fiber.Ctx) error {
	var req struct {
		OnboardID string   `json:"onboard_id"`
		WalletIDs []string `json:"wallet_ids"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	if err := h.svc.RemoveOnboardMembers(c.UserContext(), CreatorID(c), req.OnboardID, req.WalletIDs); err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"removed": true})
}

func (h *LocalizationHandler) ListOnboardMembers(c *fiber.Ctx) error {
	var req struct {
		OnboardID string `json:"onboard_id"`
		HolderID  string `json:"holder_id"`
		Page      int    `json:"page"`
		Size      int    `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.ListOnboardMembers(c.UserContext(), CreatorID(c), req.OnboardID, req.HolderID, req.Page, req.Size)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

// --- Integrations ---

func (h *LocalizationHandler) ProposeIntegration(c *fiber.Ctx) error {
	var req localization.ProposeIntegrationInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := h.svc.ProposeIntegration(c.UserContext(), CreatorID(c), req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(integ)
}

func (h *LocalizationHandler) GetIntegration(c *fiber.Ctx) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := h.svc.GetIntegration(c.UserContext(), CreatorID(c), req.IntegrationID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(integ)
}

func (h *LocalizationHandler) ListIntegrations(c *fiber.Ctx) error {
	var req struct {
		DomainID string                     `json:"domain_id"`
		Status   *models.LocalizationStatus `json:"status"`
		Page     int                        `json:"page"`
		Size     int                        `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.ListIntegrations(c.UserContext(), CreatorID(c), req.DomainID, req.Status, req.Page, req.Size)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *LocalizationHandler) AcceptIntegration(c *fiber.Ctx) error {
	var req struct {
		IntegrationID     string `json:"integration_id"`
		AcceptingDomainID string `json:"accepting_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := h.svc.AcceptIntegration(c.UserContext(), CreatorID(c), req.IntegrationID, req.AcceptingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(integ)
}

func (h *LocalizationHandler) ProposeAmendment(c *fiber.Ctx) error {
	var req struct {
		IntegrationID     string                  `json:"integration_id"`
		ProposingDomainID string                  `json:"proposing_domain_id"`
		Terms             models.IntegrationTerms `json:"terms"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	am, err := h.svc.ProposeAmendment(c.UserContext(), CreatorID(c), req.IntegrationID, req.ProposingDomainID, req.Terms)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(am)
}

func (h *LocalizationHandler) AcceptAmendment(c *fiber.Ctx) error {
	var req struct {
		AmendmentID       string `json:"amendment_id"`
		AcceptingDomainID string `json:"accepting_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	am, err := h.svc.AcceptAmendment(c.UserContext(), CreatorID(c), req.AmendmentID, req.AcceptingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(am)
}

func (h *LocalizationHandler) RejectAmendment(c *fiber.Ctx) error {
	var req struct {
		AmendmentID       string `json:"amendment_id"`
		RejectingDomainID string `json:"rejecting_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	am, err := h.svc.RejectAmendment(c.UserContext(), CreatorID(c), req.AmendmentID, req.RejectingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(am)
}

func (h *LocalizationHandler) ChangeDirections(c *fiber.Ctx) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
		ActorDomainID string `json:"actor_domain_id"`
		AllowAToB     bool   `json:"allow_a_to_b"`
		AllowBToA     bool   `json:"allow_b_to_a"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := h.svc.ChangeDirections(c.UserContext(), CreatorID(c), req.IntegrationID, req.ActorDomainID, req.AllowAToB, req.AllowBToA)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(integ)
}

func (h *LocalizationHandler) ReplaceOnboard(c *fiber.Ctx) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
		ActorDomainID string `json:"actor_domain_id"`
		OnboardID     string `json:"onboard_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := h.svc.ReplaceIntegrationOnboard(c.UserContext(), CreatorID(c), req.IntegrationID, req.ActorDomainID, req.OnboardID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(integ)
}

func (h *LocalizationHandler) Suspend(c *fiber.Ctx) error {
	return h.lifecycleAction(c, h.svc.Suspend)
}

func (h *LocalizationHandler) Reactivate(c *fiber.Ctx) error {
	return h.lifecycleAction(c, h.svc.Reactivate)
}

func (h *LocalizationHandler) ProposeTermination(c *fiber.Ctx) error {
	return h.lifecycleAction(c, h.svc.ProposeTermination)
}

func (h *LocalizationHandler) AcceptTermination(c *fiber.Ctx) error {
	return h.lifecycleAction(c, h.svc.AcceptTermination)
}

func (h *LocalizationHandler) Complete(c *fiber.Ctx) error {
	return h.lifecycleAction(c, h.svc.Complete)
}

func (h *LocalizationHandler) lifecycleAction(c *fiber.Ctx, fn func(ctx context.Context, creatorID, integrationID, actorDomainID string) (*models.LocalizationIntegration, error)) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
		ActorDomainID string `json:"actor_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	integ, err := fn(c.UserContext(), CreatorID(c), req.IntegrationID, req.ActorDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(integ)
}

func (h *LocalizationHandler) GetOrCreateIntegratedWallet(c *fiber.Ctx) error {
	var req struct {
		IntegrationID      string `json:"integration_id"`
		PurchasingDomainID string `json:"purchasing_domain_id"`
		SellingDomainID    string `json:"selling_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	wal, err := h.svc.EstablishOrGetIntegratedWallet(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(wal)
}

func (h *LocalizationHandler) GetPurchasingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID      string `json:"integration_id"`
		PurchasingDomainID string `json:"purchasing_domain_id"`
		SellingDomainID    string `json:"selling_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	cfg, err := h.svc.GetPurchasingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cfg)
}

func (h *LocalizationHandler) UpsertPurchasingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID       string `json:"integration_id"`
		PurchasingDomainID  string `json:"purchasing_domain_id"`
		SellingDomainID     string `json:"selling_domain_id"`
		AutoPostpaidEnabled bool   `json:"auto_postpaid_enabled"`
		ReplenishAmount     string `json:"replenish_amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	cfg, err := h.svc.UpsertPurchasingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID, req.AutoPostpaidEnabled, req.ReplenishAmount)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cfg)
}

func (h *LocalizationHandler) GetPostpaidObligationSummary(c *fiber.Ctx) error {
	var req struct {
		IntegrationID      string `json:"integration_id"`
		PurchasingDomainID string `json:"purchasing_domain_id"`
		SellingDomainID    string `json:"selling_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	summary, err := h.svc.GetPostpaidObligationSummary(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(summary)
}

func (h *LocalizationHandler) PurchasePosition(c *fiber.Ctx) error {
	var req localization.PurchasePositionInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	lp, err := h.svc.PurchasePosition(c.UserContext(), CreatorID(c), req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(lp)
}
