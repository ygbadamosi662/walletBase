package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/domain"
)

// DomainHandler handles Domain endpoints.
type DomainHandler struct {
	svc *domain.Service
}

// NewDomainHandler creates a new DomainHandler.
func NewDomainHandler(svc *domain.Service) *DomainHandler {
	return &DomainHandler{svc: svc}
}

func (h *DomainHandler) Create(c *fiber.Ctx) error {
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
	dom, err := h.svc.Create(c.UserContext(), CreatorID(c), domain.CreateInput{
		CustomValueID: req.CustomValueID,
		Name:          req.Name,
		Description:   req.Description,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(dom)
}

func (h *DomainHandler) Get(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	dom, err := h.svc.Get(c.UserContext(), CreatorID(c), req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(dom)
}

func (h *DomainHandler) List(c *fiber.Ctx) error {
	var req struct {
		Status *models.DomainStatus `json:"status"`
		Page   int                  `json:"page"`
		Size   int                  `json:"size"`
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

func (h *DomainHandler) Update(c *fiber.Ctx) error {
	var req struct {
		DomainID    string `json:"domain_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	dom, err := h.svc.Update(c.UserContext(), CreatorID(c), domain.UpdateInput{
		DomainID:    req.DomainID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(dom)
}

func (h *DomainHandler) Deactivate(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	dom, err := h.svc.Deactivate(c.UserContext(), CreatorID(c), req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(dom)
}

func (h *DomainHandler) Reactivate(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	dom, err := h.svc.Reactivate(c.UserContext(), CreatorID(c), req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(dom)
}

func (h *DomainHandler) Retire(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	dom, err := h.svc.Retire(c.UserContext(), CreatorID(c), req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(dom)
}
