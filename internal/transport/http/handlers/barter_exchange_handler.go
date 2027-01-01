package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/barter_exchange"
	barterrepo "wallet-base/internal/storage/repositories/barter_exchange"
)

// BarterExchangeHandler handles BarterExchange orchestration, call-in, cancellation, and configuration endpoints.
type BarterExchangeHandler struct {
	svc *barter_exchange.Service
}

// NewBarterExchangeHandler creates a new BarterExchangeHandler.
func NewBarterExchangeHandler(svc *barter_exchange.Service) *BarterExchangeHandler {
	return &BarterExchangeHandler{svc: svc}
}

func (h *BarterExchangeHandler) Initiate(c *fiber.Ctx) error {
	var req barter_exchange.InitiateInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ex, err := h.svc.Initiate(c.UserContext(), CreatorID(c), req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(ex)
}

func (h *BarterExchangeHandler) Get(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ex, err := h.svc.Get(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ex)
}

func (h *BarterExchangeHandler) List(c *fiber.Ctx) error {
	var req barterrepo.ExchangeFilter
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.List(c.UserContext(), CreatorID(c), req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) ListDueCallIns(c *fiber.Ctx) error {
	var req barterrepo.ExchangeFilter
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	req.DueCallInOnly = true
	res, err := h.svc.List(c.UserContext(), CreatorID(c), req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) CallIn(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ex, err := h.svc.CallIn(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ex)
}

func (h *BarterExchangeHandler) Cancel(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	ex, err := h.svc.Cancel(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ex)
}

func (h *BarterExchangeHandler) GetCallInEligibility(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.GetCallInEligibility(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) GetPreparationStatus(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.GetPreparationStatus(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) ListReservations(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	items, err := h.svc.ListReservations(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *BarterExchangeHandler) ListObligations(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	items, err := h.svc.ListObligations(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *BarterExchangeHandler) ListCallInAttempts(c *fiber.Ctx) error {
	var req struct {
		BarterExchangeID string `json:"barter_exchange_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	items, err := h.svc.ListCallInAttempts(c.UserContext(), CreatorID(c), req.BarterExchangeID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *BarterExchangeHandler) GetPlatformDefaults(c *fiber.Ctx) error {
	res, err := h.svc.GetPlatformDefaults(c.UserContext())
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) UpdatePlatformDefaults(c *fiber.Ctx) error {
	var req models.BarterPlatformDefaults
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.UpdatePlatformDefaults(c.UserContext(), &req)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) GetWalletBalancingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
		DomainID      string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.GetWalletBalancingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) UpsertWalletBalancingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID    string                       `json:"integration_id"`
		DomainID         string                       `json:"domain_id"`
		Enabled          bool                         `json:"enabled"`
		DefaultBalancing bool                         `json:"default_balancing"`
		Rules            []models.WalletBalancingRule `json:"rules"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.UpsertWalletBalancingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.DomainID, req.Enabled, req.DefaultBalancing, req.Rules)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) GetPositionPurchasingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID      string `json:"integration_id"`
		PurchasingDomainID string `json:"purchasing_domain_id"`
		SellingDomainID    string `json:"selling_domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.GetPositionPurchasingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) UpsertPositionPurchasingConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID      string                        `json:"integration_id"`
		PurchasingDomainID string                        `json:"purchasing_domain_id"`
		SellingDomainID    string                        `json:"selling_domain_id"`
		Enabled            bool                          `json:"enabled"`
		Rules              []models.PositionPurchaseRule `json:"rules"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.UpsertPositionPurchasingConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.PurchasingDomainID, req.SellingDomainID, req.Enabled, req.Rules)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) GetAutoCallInConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID string `json:"integration_id"`
		DomainID      string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.GetAutoCallInConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *BarterExchangeHandler) UpsertAutoCallInConfig(c *fiber.Ctx) error {
	var req struct {
		IntegrationID         string  `json:"integration_id"`
		DomainID              string  `json:"domain_id"`
		Enabled               bool    `json:"enabled"`
		RetryIntervalsSeconds []int64 `json:"retry_intervals_seconds"`
		MaxRetries            int     `json:"max_retries"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "bad_request", Message: "Invalid JSON request body"})
	}
	res, err := h.svc.UpsertAutoCallInConfig(c.UserContext(), CreatorID(c), req.IntegrationID, req.DomainID, req.Enabled, req.RetryIntervalsSeconds, req.MaxRetries)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}
