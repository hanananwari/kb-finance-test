package main

import (
	"kb-finance-test/internal/config"
	"kb-finance-test/internal/domain/repositories"
	"kb-finance-test/internal/domain/services"
	"kb-finance-test/internal/handlers"
	"kb-finance-test/internal/handlers/middleware"
	"kb-finance-test/internal/pkg/database"
	"kb-finance-test/internal/pkg/jwt"
	"kb-finance-test/internal/pkg/logger"
	"kb-finance-test/internal/seeds"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize logger
	logger.InitLogger()

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run database migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Seed data if in development
	if os.Getenv("ENVIRONMENT") == "development" {
		if err := seeds.SeedData(db); err != nil {
			log.Printf("Failed to seed data: %v", err)
		}
	}

	// Initialize repositories
	userRepo := repositories.NewGormUserRepository(db)
	customerRepo := repositories.NewGormCustomerRepository(db)
	limitRepo := repositories.NewGormLimitRepository(db)
	transactionRepo := repositories.NewGormTransactionRepository(db)

	// Initialize JWT
	jwtInstance := jwt.NewJWT(cfg.JWT.Secret, 24*time.Hour, 7*24*time.Hour)

	// Initialize services
	authService := services.NewAuthService(userRepo, jwtInstance)
	customerService := services.NewCustomerService(customerRepo, limitRepo)
	transactionService := services.NewTransactionService(transactionRepo, customerRepo, limitRepo, customerService, db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	customerHandler := handlers.NewCustomerHandler(customerService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Setup router
	router := setupRouter(authHandler, customerHandler, transactionHandler, cfg)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRouter(
	authHandler *handlers.AuthHandler,
	customerHandler *handlers.CustomerHandler,
	transactionHandler *handlers.TransactionHandler,
	cfg *config.Config,
) *gin.Engine {
	router := gin.Default()

	// Apply security middleware
	router.Use(middleware.CORS())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.RateLimitMiddleware(100, time.Minute))
	router.Use(middleware.SQLInjectionProtection())
	router.Use(middleware.XSSProtection())
	router.Use(middleware.InputValidation())

	// Public routes
	public := router.Group("/api/v1")
	{
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/refresh", authHandler.RefreshToken)
		public.POST("/auth/logout", authHandler.Logout)
	}

	// Protected routes
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	{
		// Customer routes
		customer := protected.Group("/customers")
		customer.Use(middleware.StaffOrAdminMiddleware())
		{
			customer.POST("/", customerHandler.CreateCustomer)
			customer.GET("/", customerHandler.GetCustomers)
			customer.GET("/:id", customerHandler.GetCustomer)
			customer.PUT("/:id", customerHandler.UpdateCustomer)
			customer.DELETE("/:id", customerHandler.DeleteCustomer)
			customer.GET("/:id/limits", customerHandler.GetCustomerLimits)
			customer.POST("/:id/limits", customerHandler.UpdateCustomerLimit)
		}

		// Transaction routes (with concurrent transaction handling)
		transactions := protected.Group("/transactions")
		{
			transactions.POST("/", transactionHandler.CreateTransaction)
			transactions.POST("/batch", transactionHandler.BatchCreateTransactions)
			transactions.GET("/", transactionHandler.GetTransactions)
			transactions.GET("/:id", transactionHandler.GetTransaction)
			transactions.PUT("/:id/approve", transactionHandler.ApproveTransaction)
			transactions.PUT("/:id/reject", transactionHandler.RejectTransaction)
			transactions.GET("/customer/:customer_id", transactionHandler.GetCustomerTransactions)
		}

		// User management
		users := protected.Group("/users")
		{
			users.GET("/profile", authHandler.GetProfile)
			users.PUT("/profile", authHandler.UpdateProfile)
			users.POST("/change-password", authHandler.ChangePassword)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	return router
}
