package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
	"wallet-base/internal/services/conversion"
	convrepo "wallet-base/internal/storage/repositories/conversion"
)

// ConversionHandler handles Conversion, provider, and preference endpoints.
type ConversionHandler struct {
	svc *conversion.Service
}

// NewConversionHandler creates a new ConversionHandler.
func NewConversionHandler(svc *conversion.Service) *ConversionHandler {
	return &ConversionHandler{svc: svc}
}

func (h *ConversionHandler) Convert(c *fiber.Ctx) error {
	var req struct {
		SourceType          models.ConversionValueKind `json:"source_type"`
		SourceID            string                     `json:"source_id"`
		SourceAmount        string                     `json:"source_amount"`
		DestinationType     models.ConversionValueKind `json:"destination_type"`
		DestinationID       string                     `json:"destination_id"`
		DomainContextID     string                     `json:"domain_context_id"`
		ProviderPreferences []string                   `json:"provider_preferences"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	conv, err := h.svc.Convert(c.UserContext(), CreatorID(c), conversion.ConvertInput{
		SourceType:          req.SourceType,
		SourceID:            req.SourceID,
		SourceAmount:        req.SourceAmount,
		DestinationType:     req.DestinationType,
		DestinationID:       req.DestinationID,
		DomainContextID:     req.DomainContextID,
		ProviderPreferences: req.ProviderPreferences,
	})
	if err != nil {
		var cfErr *conversion.ConversionFailedError
		if errors.As(err, &cfErr) && cfErr.Conversion != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error":         "conversion_failed",
				"message":       cfErr.Error(),
				"conversion_id": cfErr.Conversion.ID,
				"conversion":    cfErr.Conversion,
			})
		}
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(conv)
}

func (h *ConversionHandler) Get(c *fiber.Ctx) error {
	var req struct {
		ConversionID string `json:"conversion_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	conv, err := h.svc.Get(c.UserContext(), CreatorID(c), req.ConversionID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(conv)
}

func (h *ConversionHandler) List(c *fiber.Ctx) error {
	var req struct {
		DomainContextID string                   `json:"domain_context_id"`
		Status          *models.ConversionStatus `json:"status"`
		SourceID        string                   `json:"source_id"`
		DestinationID   string                   `json:"destination_id"`
		Page            int                      `json:"page"`
		Size            int                      `json:"size"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	res, err := h.svc.List(c.UserContext(), CreatorID(c), convrepo.ConversionFilter{
		DomainContextID: req.DomainContextID,
		Status:          req.Status,
		SourceID:        req.SourceID,
		DestinationID:   req.DestinationID,
		Page:            req.Page,
		Size:            req.Size,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ConversionHandler) GetTrials(c *fiber.Ctx) error {
	var req struct {
		ConversionID string `json:"conversion_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	trials, err := h.svc.GetTrials(c.UserContext(), CreatorID(c), req.ConversionID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": trials})
}

func (h *ConversionHandler) ListProviderTrials(c *fiber.Ctx) error {
	var req struct {
		ProviderCode string `json:"provider_code"`
		ConversionID string `json:"conversion_id"`
		Page         int    `json:"page"`
		Size         int    `json:"size"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	res, err := h.svc.ListTrialsByProvider(c.UserContext(), convrepo.TrialFilter{
		ProviderCode: req.ProviderCode,
		ConversionID: req.ConversionID,
		Page:         req.Page,
		Size:         req.Size,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *ConversionHandler) GetProviderPerformance(c *fiber.Ctx) error {
	var req struct {
		ProviderCode string `json:"provider_code"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	items, err := h.svc.GetProviderPerformance(c.UserContext(), req.ProviderCode)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *ConversionHandler) ListProviders(c *fiber.Ctx) error {
	var req struct {
		SupportedOnly bool `json:"supported_only"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "bad_request",
				Message: "Invalid JSON request body",
			})
		}
	}
	items, err := h.svc.ListProviders(c.UserContext(), req.SupportedOnly)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"items": items})
}

func (h *ConversionHandler) UpsertProvider(c *fiber.Ctx) error {
	var req struct {
		Code              string `json:"code"`
		Name              string `json:"name"`
		Supported         bool   `json:"supported"`
		MaxRateAgeSeconds int64  `json:"max_rate_age_seconds"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	p, err := h.svc.UpsertProvider(c.UserContext(), "platform_admin", conversion.UpsertProviderInput{
		Code:              req.Code,
		Name:              req.Name,
		Supported:         req.Supported,
		MaxRateAgeSeconds: req.MaxRateAgeSeconds,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(p)
}

func (h *ConversionHandler) SetProviderSupported(c *fiber.Ctx) error {
	var req struct {
		Code      string `json:"code"`
		Supported bool   `json:"supported"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	p, err := h.svc.SetProviderSupported(c.UserContext(), "platform_admin", req.Code, req.Supported)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(p)
}

func (h *ConversionHandler) GetPlatformPreferences(c *fiber.Ctx) error {
	prefs, err := h.svc.GetPlatformPreferences(c.UserContext())
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"providers": prefs})
}

func (h *ConversionHandler) UpdatePlatformPreferences(c *fiber.Ctx) error {
	var req struct {
		Providers []string `json:"providers"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	prefs, err := h.svc.UpdatePlatformPreferences(c.UserContext(), "platform_admin", req.Providers)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"providers": prefs})
}

func (h *ConversionHandler) GetDomainPreferences(c *fiber.Ctx) error {
	var req struct {
		DomainID string `json:"domain_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	prefs, err := h.svc.GetDomainPreferences(c.UserContext(), CreatorID(c), req.DomainID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"domain_id": req.DomainID, "providers": prefs})
}

func (h *ConversionHandler) UpdateDomainPreferences(c *fiber.Ctx) error {
	var req struct {
		DomainID  string   `json:"domain_id"`
		Providers []string `json:"providers"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	prefs, err := h.svc.UpdateDomainPreferences(c.UserContext(), CreatorID(c), req.DomainID, req.Providers)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"domain_id": req.DomainID, "providers": prefs})
}
