package middleware

import (
	"crypto/subtle"
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v2"

	"wallet-base/internal/services/creator"
	"wallet-base/internal/transport/http/handlers"
)

const localCreatorIDKey = "creator_id"

// RequireCreatorAuth validates a creator API key from either:
// 1. Authorization: Bearer <token>
// 2. JSON request body "access_token" field (VECS OS convention)
func RequireCreatorAuth(creatorSvc *creator.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(handlers.ErrorResponse{
				Error:   "unauthorized",
				Message: "Missing creator API token (provide Authorization: Bearer <token> or access_token in request body)",
			})
		}

		cr, _, err := creatorSvc.ValidateAPIKey(c.UserContext(), token)
		if err != nil {
			return handlers.WriteError(c, err)
		}

		c.Locals(localCreatorIDKey, cr.ID)
		return c.Next()
	}
}

// RequireAdminAuth validates the platform admin key from either:
// 1. Authorization: Bearer <token>
// 2. JSON request body "access_token" field (VECS OS convention)
func RequireAdminAuth(adminKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if strings.TrimSpace(adminKey) == "" {
			return c.Status(fiber.StatusForbidden).JSON(handlers.ErrorResponse{
				Error:   "forbidden",
				Message: "Platform administration is not configured",
			})
		}
		token := extractToken(c)
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(handlers.ErrorResponse{
				Error:   "unauthorized",
				Message: "Missing platform admin token",
			})
		}
		if subtle.ConstantTimeCompare([]byte(token), []byte(adminKey)) != 1 {
			return c.Status(fiber.StatusUnauthorized).JSON(handlers.ErrorResponse{
				Error:   "unauthorized",
				Message: "Invalid platform admin token",
			})
		}
		return c.Next()
	}
}

func extractToken(c *fiber.Ctx) string {
	authHeader := strings.TrimSpace(c.Get("Authorization"))
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			if tok := strings.TrimSpace(parts[1]); tok != "" {
				return tok
			}
		}
	}

	body := c.Body()
	if len(body) > 0 {
		var payload struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(body, &payload); err == nil {
			if tok := strings.TrimSpace(payload.AccessToken); tok != "" {
				return tok
			}
		}
	}
	return ""
}
