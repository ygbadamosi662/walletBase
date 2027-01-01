package handlers

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/value_unit"
	vurepo "wallet-base/internal/storage/repositories/value_unit"
)

// ValueUnitHandler handles recognised materialistic value unit endpoints.
type ValueUnitHandler struct {
	svc *value_unit.Service
}

// NewValueUnitHandler creates a new ValueUnitHandler.
func NewValueUnitHandler(svc *value_unit.Service) *ValueUnitHandler {
	return &ValueUnitHandler{svc: svc}
}

func (h *ValueUnitHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Code     string                   `json:"code"`
		Name     string                   `json:"name"`
		Category models.ValueUnitCategory `json:"category"`
		Symbol   string                   `json:"symbol"`
		Decimals int                      `json:"decimals"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	vu, err := h.svc.Create(c.UserContext(), "platform_admin", value_unit.CreateInput{
		Code:     req.Code,
		Name:     req.Name,
		Category: req.Category,
		Symbol:   req.Symbol,
		Decimals: req.Decimals,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(vu)
}

func (h *ValueUnitHandler) Get(c *fiber.Ctx) error {
	var req struct {
		ValueUnitID string `json:"value_unit_id"`
		Code        string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	var (
		vu  *models.ValueUnit
		err error
	)
	if req.ValueUnitID != "" {
		vu, err = h.svc.GetByID(c.UserContext(), req.ValueUnitID)
	} else {
		vu, err = h.svc.GetByCode(c.UserContext(), req.Code)
	}
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(vu)
}

func (h *ValueUnitHandler) List(c *fiber.Ctx) error {
	var req struct {
		Category *models.ValueUnitCategory `json:"category"`
		Status   *models.ValueUnitStatus   `json:"status"`
		Page     int                       `json:"page"`
		Size     int                       `json:"size"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	res, err := h.svc.List(c.UserContext(), vurepo.ValueUnitFilter{
		Category: req.Category,
		Status:   req.Status,
		Page:     req.Page,
		Size:     req.Size,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ValueUnitHandler) Activate(c *fiber.Ctx) error {
	return h.transition(c, h.svc.Activate)
}

func (h *ValueUnitHandler) Deactivate(c *fiber.Ctx) error {
	return h.transition(c, h.svc.Deactivate)
}

func (h *ValueUnitHandler) Retire(c *fiber.Ctx) error {
	return h.transition(c, h.svc.Retire)
}

func (h *ValueUnitHandler) transition(c *fiber.Ctx, fn func(c context.Context, actorID, id string) (*models.ValueUnit, error)) error {
	var req struct {
		ValueUnitID string `json:"value_unit_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	vu, err := fn(c.UserContext(), "platform_admin", req.ValueUnitID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(vu)
}
