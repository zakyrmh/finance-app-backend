package routes

import (
	"finance-app/handlers"
	"finance-app/repositories"
	"finance-app/services"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SetupRoutes mendaftarkan semua endpoint API dengan Dependency Injection pool
func SetupRoutes(app *fiber.App, pool *pgxpool.Pool) {
	api := app.Group("/api/v1")

	api.Get("/health", func(c fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "success"})
	})

	// 1. Auth Routes (Publik)
	authRepo := repositories.NewAuthRepository(pool)
	authService := services.NewAuthService(authRepo)
	authHandler := handlers.NewAuthHandler(authService)

	api.Post("/auth/register", authHandler.Register)
	api.Post("/auth/login", authHandler.Login)
	api.Post("/auth/logout", authHandler.Logout)

	// 2. PRIVATE ROUTES (Wajib melewati JWT Middleware)
	private := api.Group("/", handlers.JWTMiddleware())

	// Auth (Current User Profile)
	private.Get("/auth/me", authHandler.Me)

	// Wallets
	walletRepo := repositories.NewWalletRepository(pool)
	walletService := services.NewWalletService(walletRepo)
	walletHandler := handlers.NewWalletHandler(walletService)
	wallets := private.Group("/wallets")
	wallets.Post("/", walletHandler.Create)
	wallets.Get("/", walletHandler.GetAll)
	wallets.Put("/:id", walletHandler.Update)
	wallets.Delete("/:id", walletHandler.Delete)

	// Categories
	categoryRepo := repositories.NewCategoryRepository(pool)
	categoryService := services.NewCategoryService(categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	categories := private.Group("/categories")
	categories.Post("/", categoryHandler.Create)
	categories.Get("/", categoryHandler.GetAll)
	categories.Put("/:id", categoryHandler.Update)
	categories.Delete("/:id", categoryHandler.Delete)

	// Debts
	debtRepo := repositories.NewDebtRepository(pool)
	trxRepo := repositories.NewTransactionRepository(pool)
	debtService := services.NewDebtService(debtRepo, walletRepo, trxRepo, categoryRepo)
	debtHandler := handlers.NewDebtHandler(debtService)

	// Transactions
	trxService := services.NewTransactionService(trxRepo, categoryRepo, walletRepo, debtRepo)
	trxHandler := handlers.NewTransactionHandler(trxService)
	transactions := private.Group("/transactions")
	transactions.Post("/", trxHandler.Create)
	transactions.Get("/", trxHandler.GetList)
	transactions.Get("/:id", trxHandler.GetDetail)
	transactions.Put("/:id", trxHandler.Update)
	transactions.Delete("/:id", trxHandler.SoftDelete)

	debts := private.Group("/debts")
	debts.Post("/", debtHandler.Create)
	debts.Get("/", debtHandler.GetAll)
	debts.Put("/:id", debtHandler.Update)
	debts.Delete("/:id", debtHandler.Delete)
}
