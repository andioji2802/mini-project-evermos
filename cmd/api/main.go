package main

import (
	"log"
	"mini-project-evermos/database"
	"mini-project-evermos/internal/config"
	"mini-project-evermos/internal/controllers"
	"mini-project-evermos/internal/middleware"
	"mini-project-evermos/internal/repositories"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()
	log.Println("Configuration loaded successfully")

	// Connect to database
	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Connected to database successfully")

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migrated successfully")

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	storeRepo := repositories.NewStoreRepository(db)
	addressRepo := repositories.NewAddressRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	productRepo := repositories.NewProductRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, storeRepo, &utils.Config{JWTSecret: cfg.JWTSecret})
	userService := services.NewUserService(userRepo)
	storeService := services.NewStoreService(storeRepo)
	addressService := services.NewAddressService(addressRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	productService := services.NewProductService(productRepo, storeRepo)
	transactionService := services.NewTransactionService(transactionRepo, productRepo, addressRepo)

	// Initialize controllers
	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController(userService)
	storeController := controllers.NewStoreController(storeService)
	addressController := controllers.NewAddressController(addressService)
	categoryController := controllers.NewCategoryController(categoryService)
	productController := controllers.NewProductController(productService, storeService)
	transactionController := controllers.NewTransactionController(transactionService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Evermos API",
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))
	app.Use(logger.New())

	// Serve static files (for uploaded images)
	app.Static("/uploads", "./uploads")

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"message": "Evermos API is running",
		})
	})

	// Routes
	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)

	// User routes (protected)
	user := api.Group("/users")
	user.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	user.Get("/profile", userController.GetProfile)
	user.Put("/profile", userController.UpdateProfile)
	user.Put("/change-password", userController.ChangePassword)

	// Store routes (protected)
	store := api.Group("/stores")
	store.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	store.Get("/my-store", storeController.GetMyStore)
	store.Put("/my-store", storeController.UpdateMyStore)

	// Address routes (protected)
	address := api.Group("/addresses")
	address.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	address.Get("/", addressController.GetAddresses)
	address.Get("/:id", addressController.GetAddress)
	address.Post("/", addressController.CreateAddress)
	address.Put("/:id", addressController.UpdateAddress)
	address.Delete("/:id", addressController.DeleteAddress)
	address.Put("/:id/primary", addressController.SetPrimaryAddress)

	// Category routes
	category := api.Group("/categories")
	category.Get("/", categoryController.GetCategories)
	category.Get("/:id", categoryController.GetCategory)

	// Admin only category routes
	adminCategory := category.Group("")
	adminCategory.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	adminCategory.Use(middleware.AdminMiddleware)
	adminCategory.Post("/", categoryController.CreateCategory)
	adminCategory.Put("/:id", categoryController.UpdateCategory)
	adminCategory.Delete("/:id", categoryController.DeleteCategory)

	// Product routes
	product := api.Group("/products")
	product.Get("/", productController.GetProducts)
	product.Get("/:id", productController.GetProduct)

	// Protected product routes
	protectedProduct := product.Group("")
	protectedProduct.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	protectedProduct.Get("/my-products", productController.GetMyProducts)
	protectedProduct.Post("/", productController.CreateProduct)
	protectedProduct.Put("/:id", productController.UpdateProduct)
	protectedProduct.Delete("/:id", productController.DeleteProduct)
	protectedProduct.Post("/:id/upload-image", productController.UploadProductImage)

	// Transaction routes (protected)
	transaction := api.Group("/transactions")
	transaction.Use(middleware.AuthMiddleware(&utils.Config{JWTSecret: cfg.JWTSecret}))
	transaction.Get("/", transactionController.GetTransactions)
	transaction.Get("/:id", transactionController.GetTransaction)
	transaction.Post("/", transactionController.CreateTransaction)
	transaction.Put("/:id/cancel", transactionController.CancelTransaction)

	// 404 Handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Endpoint not found",
		})
	})

	// Start server
	log.Println("🚀 Server starting on :8080")
	log.Fatal(app.Listen(":8080"))
}
