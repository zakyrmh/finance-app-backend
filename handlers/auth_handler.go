package handlers

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"finance-app/models"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	Service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{Service: service}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	tokenString, user, err := h.Service.Register(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	setAuthCookie(c, tokenString)

	return c.Status(201).JSON(fiber.Map{
		"message": "Register berhasil",
		"data":    user,
	})
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	tokenString, user, err := h.Service.Login(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	setAuthCookie(c, tokenString)

	return c.Status(200).JSON(fiber.Map{
		"message": "Login berhasil",
		"data":    user,
	})
}

// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Now().Add(-1 * time.Hour),
		HTTPOnly: true,
		Secure:   cookieSecure(),
		SameSite: "Lax",
	})

	return c.Status(200).JSON(fiber.Map{
		"message": "Logout berhasil",
	})
}

// GET /api/v1/auth/me
func (h *AuthHandler) Me(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	user, err := h.Service.GetMe(c.Context(), userID)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Data user berhasil diambil",
		"data":    user,
	})
}

func setAuthCookie(c fiber.Ctx, tokenString string) {
	// SET HTTP-ONLY COOKIE (Sangat aman dari XSS attack)
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    tokenString,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true, // JavaScript tidak bisa membaca cookie ini
		Secure:   cookieSecure(),
		SameSite: "Lax",
	})
}

// cookieSecure: COOKIE_SECURE menang bila di-set; selain itu default true,
// kecuali APP_ENV development/local.
func cookieSecure() bool {
	if v := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	return env != "development" && env != "local"
}

// ---------------------------------------------------------
// JWT MIDDLEWARE UNTUK MELINDUNGI ENDPOINT
// ---------------------------------------------------------
func JWTMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Ambil token dari HttpOnly Cookie
		tokenString := c.Cookies("token")

		// Cadangan: Jika dari cookie kosong, cek header Authorization (Bearer Token) untuk fleksibilitas Postman
		if tokenString == "" {
			authHeader := c.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if tokenString == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: Silakan login terlebih dahulu"})
		}

		secretKey := os.Getenv("JWT_SECRET_KEY")

		// Parse token dengan validasi signing method (mencegah algorithm confusion attack)
		token, err := jwt.ParseWithClaims(
			tokenString,
			&jwt.MapClaims{},
			func(token *jwt.Token) (interface{}, error) {
				// Pastikan signing method adalah HMAC (HS256/HS384/HS512)
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secretKey), nil
			},
			// Hanya izinkan HS256 — mencegah alg:none dan algorithm switching
			jwt.WithValidMethods([]string{"HS256"}),
			// Token wajib memiliki expiration time
			jwt.WithExpirationRequired(),
		)

		if err != nil || !token.Valid {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: Token tidak valid atau kedaluwarsa"})
		}

		// Ekstrak user_id dari claims dan simpan ke Locals Fiber agar bisa dipakai handler selanjutnya
		claims, ok := token.Claims.(*jwt.MapClaims)
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: Gagal membaca klaim token"})
		}

		c.Locals("user_id", (*claims)["user_id"])

		return c.Next()
	}
}
