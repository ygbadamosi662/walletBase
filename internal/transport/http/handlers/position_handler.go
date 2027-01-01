package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/position"
	posrepo "wallet-base/internal/storage/repositories/position"
)

// PositionHandler handles Position issuance and settlement endpoints.
type PositionHandler struct {
	svc *position.Service
}

// NewPositionHandler creates a new PositionHandler.
func NewPositionHandler(svc *position.Service) *PositionHandler {
	return &PositionHandler{svc: svc}
}

func (h *PositionHandler) Create(c *fiber.Ctx) error {
	var req struct {
		DomainID  string                 `json:"domain_id"`
		WalletID  string                 `json:"wallet_id"`
		Quantity  string                 `json:"quantity"`
		Reference *models.TypedReference `json:"reference,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	pos, err := h.svc.Create(c.UserContext(), CreatorID(c), position.CreateInput{
		DomainID:  req.DomainID,
		WalletID:  req.WalletID,
		Quantity:  req.Quantity,
		Reference: req.Reference,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(pos)
}

func (h *PositionHandler) Get(c *fiber.Ctx) error {
	var req struct {
		PositionID string `json:"position_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	pos, err := h.svc.Get(c.UserContext(), CreatorID(c), req.PositionID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(pos)
}

func (h *PositionHandler) List(c *fiber.Ctx) error {
	var req struct {
		DomainID      string `json:"domain_id"`
		WalletID      string `json:"wallet_id"`
		Settled       *bool  `json:"settled"`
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
	res, err := h.svc.List(c.UserContext(), CreatorID(c), posrepo.PositionFilter{
		DomainID:      req.DomainID,
		WalletID:      req.WalletID,
		Settled:       req.Settled,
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

func (h *PositionHandler) ListUnsettled(c *fiber.Ctx) error {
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
	unsettled := false
	res, err := h.svc.List(c.UserContext(), CreatorID(c), posrepo.PositionFilter{
		DomainID:      req.DomainID,
		WalletID:      req.WalletID,
		Settled:       &unsettled,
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

func (h *PositionHandler) Settle(c *fiber.Ctx) error {
	var req struct {
		PositionID string `json:"position_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	pos, err := h.svc.Settle(c.UserContext(), CreatorID(c), req.PositionID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(pos)
}

func (h *PositionHandler) BulkSettle(c *fiber.Ctx) error {
	var req struct {
		DomainID      string   `json:"domain_id"`
		PositionIDs   []string `json:"position_ids"`
		WalletID      string   `json:"wallet_id"`
		WalletIDs     []string `json:"wallet_ids"`
		ReferenceType string   `json:"reference_type"`
		ReferenceID   string   `json:"reference_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	res, err := h.svc.BulkSettle(c.UserContext(), CreatorID(c), position.BulkSettleInput{
		DomainID:      req.DomainID,
		PositionIDs:   req.PositionIDs,
		WalletID:      req.WalletID,
		WalletIDs:     req.WalletIDs,
		ReferenceType: req.ReferenceType,
		ReferenceID:   req.ReferenceID,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}
