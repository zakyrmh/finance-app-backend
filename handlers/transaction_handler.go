package handlers

import (
	"finance-app/models"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
)

type TransactionHandler struct {
	Service *services.TransactionService
}

func NewTransactionHandler(service *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{Service: service}
}

// POST /api/v1/transactions
func (h *TransactionHandler) Create(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	var req models.TransactionCreateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	req.UserID = userID

	trx, err := h.Service.CreateTransaction(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Transaksi berhasil dicatat",
		"data":    trx,
	})
}

// GET /api/v1/transactions?page=1&limit=20
func (h *TransactionHandler) GetList(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	pagination := models.ParsePagination(c.Query("page"), c.Query("limit"))

	trxs, err := h.Service.GetUserTransactions(c.Context(), userID, pagination)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Riwayat transaksi berhasil diambil",
		"page":    pagination.Page,
		"limit":   pagination.Limit,
		"data":    trxs,
	})
}

// GET /api/v1/transactions/:id — detail transaksi + item + category_name per item
func (h *TransactionHandler) GetDetail(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	trx, err := h.Service.GetTransactionByID(c.Context(), c.Params("id"), userID)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Detail transaksi berhasil diambil",
		"data":    trx,
	})
}

// PUT /api/v1/transactions/:id — edit transaksi (semua field + item)
func (h *TransactionHandler) Update(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")
	var req models.UpdateTransactionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	// user_id selalu dari token, bukan dari body
	req.UserID = userID

	trx, err := h.Service.UpdateTransaction(c.Context(), id, userID, req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Transaksi berhasil diperbarui",
		"data":    trx,
	})
}

// DELETE /api/v1/transactions/:id — batalkan transaksi (soft delete, saldo dikembalikan)
func (h *TransactionHandler) SoftDelete(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")
	if err := h.Service.SoftDeleteTransaction(c.Context(), id, userID); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Transaksi berhasil dibatalkan"})
}
