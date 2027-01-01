package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/services/wallet"
	userepo "wallet-base/internal/storage/repositories/usage"
	walletrepo "wallet-base/internal/storage/repositories/wallet"
)

// WalletHandler handles Wallet endpoints.
type WalletHandler struct {
	svc *wallet.Service
}

// NewWalletHandler creates a new WalletHandler.
func NewWalletHandler(svc *wallet.Service) *WalletHandler {
	return &WalletHandler{svc: svc}
}

func (h *WalletHandler) Create(c *fiber.Ctx) error {
	var req struct {
		DomainID  string                 `json:"domain_id"`
		OwnerType models.WalletOwnerType `json:"owner_type"`
		OwnerID   string                 `json:"owner_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	w, err := h.svc.Create(c.UserContext(), CreatorID(c), wallet.CreateInput{
		DomainID:  req.DomainID,
		OwnerType: req.OwnerType,
		OwnerID:   req.OwnerID,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(w)
}

func (h *WalletHandler) Get(c *fiber.Ctx) error {
	var req struct {
		WalletID string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	w, err := h.svc.Get(c.UserContext(), CreatorID(c), req.WalletID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(w)
}

func (h *WalletHandler) List(c *fiber.Ctx) error {
	var req struct {
		DomainID      string                  `json:"domain_id"`
		OwnerType     *models.WalletOwnerType `json:"owner_type"`
		OwnerID       string                  `json:"owner_id"`
		OwnerIDs      []string                `json:"owner_ids"`
		Status        *models.WalletStatus    `json:"status"`
		MinBalance    *decimal.Decimal        `json:"min_balance"`
		MaxBalance    *decimal.Decimal        `json:"max_balance"`
		CreatedAfter  *time.Time              `json:"created_after"`
		CreatedBefore *time.Time              `json:"created_before"`
		UpdatedAfter  *time.Time              `json:"updated_after"`
		UpdatedBefore *time.Time              `json:"updated_before"`
		Page          int                     `json:"page"`
		Size          int                     `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	res, err := h.svc.List(c.UserContext(), CreatorID(c), walletrepo.WalletFilter{
		DomainID:      req.DomainID,
		OwnerType:     req.OwnerType,
		OwnerID:       req.OwnerID,
		OwnerIDs:      req.OwnerIDs,
		Status:        req.Status,
		MinBalance:    req.MinBalance,
		MaxBalance:    req.MaxBalance,
		CreatedAfter:  req.CreatedAfter,
		CreatedBefore: req.CreatedBefore,
		UpdatedAfter:  req.UpdatedAfter,
		UpdatedBefore: req.UpdatedBefore,
		Page:          req.Page,
		Size:          req.Size,
	})
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *WalletHandler) Activate(c *fiber.Ctx) error {
	var req struct {
		WalletID string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	w, err := h.svc.Activate(c.UserContext(), CreatorID(c), req.WalletID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(w)
}

func (h *WalletHandler) Deactivate(c *fiber.Ctx) error {
	var req struct {
		WalletID string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	w, err := h.svc.Deactivate(c.UserContext(), CreatorID(c), req.WalletID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(w)
}

func (h *WalletHandler) Close(c *fiber.Ctx) error {
	var req struct {
		WalletID string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	w, err := h.svc.Close(c.UserContext(), CreatorID(c), req.WalletID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(w)
}

func (h *WalletHandler) GetBalance(c *fiber.Ctx) error {
	var req struct {
		WalletID string `json:"wallet_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	bal, err := h.svc.GetBalance(c.UserContext(), CreatorID(c), req.WalletID)
	if err != nil {
		return WriteError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(bal)
}

func (h *WalletHandler) GetAccountingHistory(c *fiber.Ctx) error {
	var req struct {
		DomainID      string                       `json:"domain_id"`
		WalletID      string                       `json:"wallet_id"`
		RecordType    *models.AccountingRecordType `json:"record_type"`
		ReferenceType string                       `json:"reference_type"`
		ReferenceID   string                       `json:"reference_id"`
		Page          int                          `json:"page"`
		Size          int                          `json:"size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid JSON request body",
		})
	}
	res, err := h.svc.GetAccountingHistory(c.UserContext(), CreatorID(c), userepo.AccountingFilter{
		DomainID:      req.DomainID,
		WalletID:      req.WalletID,
		RecordType:    req.RecordType,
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
