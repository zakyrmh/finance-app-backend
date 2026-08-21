package handlers

import (
	"errors"
	"log"

	"finance-app/models"

	"github.com/gofiber/fiber/v3"
)

// handleError memeriksa tipe error dan mengembalikan HTTP status code yang tepat.
// - AppError (bisnis) → gunakan code & message dari error
// - Error lain (internal) → log ke server, kembalikan pesan generik 500 ke client
func handleError(c fiber.Ctx, err error) error {
	var appErr *models.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.Code).JSON(fiber.Map{"error": appErr.Message})
	}

	// Jangan ekspos detail error internal (SQL, koneksi, dsb) ke client
	log.Printf("Internal server error: %v", err)
	return c.Status(500).JSON(fiber.Map{"error": "Terjadi kesalahan internal pada server"})
}
