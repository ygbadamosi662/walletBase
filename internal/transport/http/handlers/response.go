package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/models"
)

// ErrorResponse is the standard JSON error envelope.
type ErrorResponse struct {
	Error   string                        `json:"error"`
	Message string                        `json:"message"`
	Details []models.FieldValidationError `json:"details,omitempty"`
}

// CreatorID returns the authenticated creator ID set by RequireCreatorAuth.
func CreatorID(c *fiber.Ctx) string {
	id, _ := c.Locals("creator_id").(string)
	return id
}

// WriteError maps domain errors to consistent HTTP status codes and JSON envelopes.
func WriteError(c *fiber.Ctx, err error) error {
	var verrs *models.ValidationErrors
	if errors.As(err, &verrs) {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(ErrorResponse{
			Error:   "validation_failed",
			Message: verrs.Error(),
			Details: verrs.Errors,
		})
	}

	switch {
	case errors.Is(err, models.ErrValidation):
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: err.Error(),
		})
	case errors.Is(err, models.ErrUnauthorized):
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
			Error:   "unauthorized",
			Message: err.Error(),
		})
	case errors.Is(err, models.ErrForbidden):
		return c.Status(fiber.StatusForbidden).JSON(ErrorResponse{
			Error:   "forbidden",
			Message: err.Error(),
		})
	case errors.Is(err, models.ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	case errors.Is(err, models.ErrConflict):
		return c.Status(fiber.StatusConflict).JSON(ErrorResponse{
			Error:   "conflict",
			Message: err.Error(),
		})
	case errors.Is(err, models.ErrRateLimited):
		return c.Status(fiber.StatusTooManyRequests).JSON(ErrorResponse{
			Error:   "rate_limit_exceeded",
			Message: err.Error(),
		})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "internal_error",
			Message: "An internal error occurred",
		})
	}
}
