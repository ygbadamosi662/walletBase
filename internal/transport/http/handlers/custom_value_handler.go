package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/custom_value"
)

// CustomValueHandler handles CustomValue endpoints.
type CustomValueHandler struct {
	svc *custom_value.Service
}

// NewCustomValueHandler creates a new CustomValueHandler.
func NewCustomValueHandler(svc *custom_value.Service) *CustomValueHandler {
	return &CustomValueHandler{svc: svc}
}

func (h *CustomValueHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Code               string `json:"code"`
		Name               string `json:"name"`
		Description        string `json:"description"`
		BackingValueUnitID string `json:"backing_value_unit_id"`
		BackingAmount      string `json:"backing_amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Create(c.UserContext(), CreatorID(c), custom_value.CreateInput{
		Code:               req.Code,
		Name:               req.Name,
		Description:        req.Description,
		BackingValueUnitID: req.BackingValueUnitID,
		BackingAmount:      req.BackingAmount,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(cv)
}

func (h *CustomValueHandler) Get(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Get(c.UserContext(), CreatorID(c), req.CustomValueID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) List(c *fiber.Ctx) error {
	var req struct {
		Status *models.CustomValueStatus `json:"status"`
		Page   int                       `json:"page"`
		Size   int                       `json:"size"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	res, err := h.svc.List(c.UserContext(), CreatorID(c), req.Status, req.Page, req.Size)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *CustomValueHandler) Update(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
		Name          string `json:"name"`
		Description   string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Update(c.UserContext(), CreatorID(c), custom_value.UpdateInput{
		CustomValueID: req.CustomValueID,
		Name:          req.Name,
		Description:   req.Description,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) Deactivate(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Deactivate(c.UserContext(), CreatorID(c), req.CustomValueID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) Reactivate(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Reactivate(c.UserContext(), CreatorID(c), req.CustomValueID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) Invalidate(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
		Reason        string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Invalidate(c.UserContext(), CreatorID(c), req.CustomValueID, req.Reason)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) RestoreValidity(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.RestoreValidity(c.UserContext(), CreatorID(c), req.CustomValueID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}

func (h *CustomValueHandler) Retire(c *fiber.Ctx) error {
	var req struct {
		CustomValueID string `json:"custom_value_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cv, err := h.svc.Retire(c.UserContext(), CreatorID(c), req.CustomValueID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cv)
}
