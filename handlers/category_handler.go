package handlers

import (
	"finance-app/models"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
)

type CategoryHandler struct {
	Service *services.CategoryService
}

func NewCategoryHandler(service *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: service}
}

// POST /api/v1/categories
func (h *CategoryHandler) Create(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	var req models.CategoryCreateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	req.UserID = userID

	category, err := h.Service.CreateCategory(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Kategori berhasil dibuat",
		"data":    category,
	})
}

// GET /api/v1/categories
func (h *CategoryHandler) GetAll(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	categories, err := h.Service.GetUserCategories(c.Context(), userID)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Daftar kategori berhasil diambil",
		"data":    categories,
	})
}

// PUT /api/v1/categories/:id
func (h *CategoryHandler) Update(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")
	var req models.CategoryUpdateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	if err := h.Service.UpdateCategory(c.Context(), id, userID, req); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Kategori berhasil diperbarui"})
}

// DELETE /api/v1/categories/:id
func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: User ID tidak ditemukan di token"})
	}

	id := c.Params("id")
	if err := h.Service.DeleteCategory(c.Context(), id, userID); err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{"message": "Kategori berhasil dihapus"})
}
