package paymentlink

import (
	"encoding/json"

	"github.com/bracomil/bracomil-internal-api-back/cmd/pkg/logger"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	log *logger.Logger
	svc *Service
}

func NewHandler(log *logger.Logger, svc *Service) *Handler {
	return &Handler{log: log, svc: svc}
}

// LookupOrder — GET /payment-link/orders/:number
func (h *Handler) LookupOrder(c fiber.Ctx) error {
	number := c.Params("number")
	out, err := h.svc.LookupOrder(c.Context(), number)
	if err != nil {
		h.log.Error("lookup order failed", "err", err, "number", number)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"message": "failed to lookup order on Bling",
			"error":   err.Error(),
		})
	}
	return c.JSON(out)
}

// CreateLink — POST /payment-link
func (h *Handler) CreateLink(c fiber.Ctx) error {
	var req CreateLinkRequest
	if err := json.Unmarshal(c.BodyRaw(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	if req.AmountCents <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "amountCents must be greater than zero",
		})
	}
	if req.Installments < 1 || req.Installments > 24 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "installments must be between 1 and 24",
		})
	}

	out, err := h.svc.CreateLink(c.Context(), req)
	if err != nil {
		h.log.Error("create payment link failed", "err", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"message": "failed to create payment link on Cielo",
			"error":   err.Error(),
		})
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}
