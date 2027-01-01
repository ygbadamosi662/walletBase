package handlers

import (
	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services/creator"
)

// CreatorHandler handles creator onboarding and API credential management.
type CreatorHandler struct {
	svc *creator.Service
}

// NewCreatorHandler creates a new CreatorHandler.
func NewCreatorHandler(svc *creator.Service) *CreatorHandler {
	return &CreatorHandler{svc: svc}
}

func (h *CreatorHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Name           string `json:"name"`
		InitialKeyName string `json:"initial_key_name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cr, cred, apiKey, err := h.svc.CreateCreator(c.UserContext(), req.Name, req.InitialKeyName)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"creator":    cr,
		"credential": cred,
		"api_key":    apiKey,
	})
}

func (h *CreatorHandler) Get(c *fiber.Ctx) error {
	cr, err := h.svc.GetCreator(c.UserContext(), CreatorID(c))
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(cr)
}

func (h *CreatorHandler) ListCredentials(c *fiber.Ctx) error {
	items, err := h.svc.ListCredentials(c.UserContext(), CreatorID(c))
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *CreatorHandler) IssueCredential(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	cred, apiKey, err := h.svc.IssueCredential(c.UserContext(), CreatorID(c), req.Name)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"credential": cred,
		"api_key":    apiKey,
	})
}

func (h *CreatorHandler) RotateCredential(c *fiber.Ctx) error {
	var req struct {
		CredentialID string `json:"credential_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	cred, apiKey, err := h.svc.RotateCredential(c.UserContext(), CreatorID(c), req.CredentialID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"credential": cred,
		"api_key":    apiKey,
	})
}

func (h *CreatorHandler) RevokeCredential(c *fiber.Ctx) error {
	var req struct {
		CredentialID string `json:"credential_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	if err := h.svc.RevokeCredential(c.UserContext(), CreatorID(c), req.CredentialID); err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"revoked": true})
}
