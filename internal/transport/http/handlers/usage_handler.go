package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/usage"
	userepo "wallet-base/internal/storage/repositories/usage"
)

// UsageHandler handles Usage accounting endpoints.
type UsageHandler struct {
	svc *usage.Service
}

// NewUsageHandler creates a new UsageHandler.
func NewUsageHandler(svc *usage.Service) *UsageHandler {
	return &UsageHandler{svc: svc}
}

func (h *UsageHandler) Create(c *fiber.Ctx) error {
	var req struct {
		DomainID  string                 `json:"domain_id"`
		WalletID  string                 `json:"wallet_id"`
		Quantity  string                 `json:"quantity"`
		Reference *models.TypedReference `json:"reference"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	u, err := h.svc.Create(c.UserContext(), CreatorID(c), usage.CreateInput{
		DomainID:  req.DomainID,
		WalletID:  req.WalletID,
		Quantity:  req.Quantity,
		Reference: req.Reference,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(u)
}

func (h *UsageHandler) Get(c *fiber.Ctx) error {
	var req struct {
		UsageID string `json:"usage_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	u, err := h.svc.Get(c.UserContext(), CreatorID(c), req.UsageID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(u)
}

func (h *UsageHandler) List(c *fiber.Ctx) error {
	var req struct {
		DomainID      string `json:"domain_id"`
		WalletID      string `json:"wallet_id"`
		ReferenceType string `json:"reference_type"`
		ReferenceID   string `json:"reference_id"`
		Page          int    `json:"page"`
		Size          int    `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	res, err := h.svc.List(c.UserContext(), CreatorID(c), userepo.UsageFilter{
		DomainID:      req.DomainID,
		WalletID:      req.WalletID,
		ReferenceType: req.ReferenceType,
		ReferenceID:   req.ReferenceID,
		Page:          req.Page,
		Size:          req.Size,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}
