package handlers

import (
	"finance-app/models"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
)

type DebtHandler struct {
	Service *services.DebtService
}

func NewDebtHandler(service *services.DebtService) *DebtHandler {
	return &DebtHandler{Service: service}
}

func (h *DebtHandler) Create(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req models.DebtCreateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	req.UserID = userID

	debt, err := h.Service.CreateDebt(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Data hutang/piutang berhasil dicatat",
		"data":    debt,
	})
}

// GET /api/v1/debts?page=1&limit=20
func (h *DebtHandler) GetAll(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	pagination := models.ParsePagination(c.Query("page"), c.Query("limit"))

	debts, err := h.Service.GetUserDebts(c.Context(), userID, pagination)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Data hutang/piutang berhasil diambil",
		"page":    pagination.Page,
		"limit":   pagination.Limit,
		"data":    debts,
	})
}

func (h *DebtHandler) Update(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	id := c.Params("id")
	var req models.DebtUpdateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	if err := h.Service.UpdateDebt(c.Context(), id, userID, req); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Data hutang/piutang berhasil diperbarui"})
}

func (h *DebtHandler) Delete(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	id := c.Params("id")
	if err := h.Service.DeleteDebt(c.Context(), id, userID); err != nil {
		return handleError(c, err)
	}
	return c.Status(200).JSON(fiber.Map{"message": "Data hutang/piutang berhasil dihapus"})
}
