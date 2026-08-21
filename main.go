package main

import (
	"log"
	"os"
	"strings"

	"finance-app/database"
	"finance-app/routes"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load environment variables dari file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: File .env tidak ditemukan, menggunakan environment system")
	}

	// 2. Validasi JWT_SECRET_KEY wajib ada (mencegah sign/verify token dengan key kosong)
	if os.Getenv("JWT_SECRET_KEY") == "" {
		log.Fatal("❌ FATAL: JWT_SECRET_KEY belum diatur. Aplikasi tidak bisa berjalan tanpa secret key.")
	}

	// 3. Hubungkan ke Database
	pool, err := database.Connect()
	if err != nil {
		log.Fatalf("❌ Gagal memulai server: %v\n", err)
	}
	// Pastikan koneksi ditutup saat main() selesai / aplikasi mati
	defer database.Close(pool)

	// 4. Inisialisasi aplikasi Fiber v3
	app := fiber.New(fiber.Config{
		AppName: "Finance Backend API v1.0",
	})

	// Middleware
	app.Use(logger.New())

	// Konfigurasi CORS — hanya izinkan origin yang didaftarkan di env ALLOWED_ORIGINS
	// Contoh .env: ALLOWED_ORIGINS=http://localhost:3000,https://finance.example.com
	allowedOrigins := []string{"http://localhost:3000"}
	if envOrigins := os.Getenv("ALLOWED_ORIGINS"); envOrigins != "" {
		allowedOrigins = strings.Split(envOrigins, ",")
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// 5. Daftarkan Routes
	routes.SetupRoutes(app, pool)

	// 6. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Menjalankan server di http://localhost:%s\n", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("❌ Server error: %v\n", err)
	}
}
