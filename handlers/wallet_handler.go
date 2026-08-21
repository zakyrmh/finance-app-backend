package handlers

import (
	"finance-app/models"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
)

type WalletHandler struct {
	Service *services.WalletService
}

func NewWalletHandler(service *services.WalletService) *WalletHandler {
	return &WalletHandler{Service: service}
}

// POST /api/v1/wallets
func (h *WalletHandler) Create(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	var req models.WalletCreateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	// Override user_id dari JWT, abaikan yang dikirim client
	req.UserID = userID

	wallet, err := h.Service.CreateWallet(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Dompet berhasil dibuat",
		"data":    wallet,
	})
}

// GET /api/v1/wallets?page=1&limit=20
func (h *WalletHandler) GetAll(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	pagination := models.ParsePagination(c.Query("page"), c.Query("limit"))

	wallets, err := h.Service.GetUserWallets(c.Context(), userID, pagination)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Data dompet berhasil diambil",
		"page":    pagination.Page,
		"limit":   pagination.Limit,
		"data":    wallets,
	})
}

// PUT /api/v1/wallets/:id
func (h *WalletHandler) Update(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")
	var req models.WalletUpdateRequest

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	if err := h.Service.UpdateWallet(c.Context(), id, userID, req); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Nama dompet berhasil diubah"})
}

// DELETE /api/v1/wallets/:id
func (h *WalletHandler) Delete(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")

	if err := h.Service.DeleteWallet(c.Context(), id, userID); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Dompet berhasil dihapus"})
}
