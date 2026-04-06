package routes

import (
	"ecommerce/internal/application/services"
	"ecommerce/internal/infrastructure/middleware"
	"ecommerce/internal/infrastructure/persistence/postgres"
	"ecommerce/internal/presentation/handlers"
	"ecommerce/internal/presentation/http"
	"ecommerce/pkg/utils/response"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all API routes
func RegisterRoutes(router *gin.Engine) {
	// Initialize repositories
	userRepo := postgres.NewUserRepositoryFromDB()
	storeRepo := postgres.NewStoreRepositoryFromDB()

	// Initialize services
	userService := services.NewUserService(userRepo)
	authService := services.NewAuthService(userRepo)
	storeService := services.NewStoreService(storeRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService, storeService)
	authHandler := handlers.NewAuthHandler(authService)
	storeHandler := handlers.NewStoreHandler(storeService)

	// Health check
	router.GET("/", func(c *gin.Context) {
		response.Ok(c, "Welcome to the E-commerce API", nil)
	})

	// Auth routes (public)
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/login", authHandler.Login)
	}

	// User routes
	userRoutes := router.Group("/api/user")
	{
		// Public routes
		userRoutes.POST("/register", userHandler.CreateUser)

		// Protected routes
		userRoutes.GET("/profile", middleware.AuthMiddleware(), userHandler.GetUserById)
	}

	// Store routes
	storeRoutes := router.Group("/api/stores")
	{
		// Protected routes
		storeRoutes.GET("/", storeHandler.GetStoresByStoreName)
		storeRoutes.POST("/", middleware.AuthMiddleware(), storeHandler.CreateStore)
	}
}

// For backward compatibility with old request types from pkg/utils
type (
	CreateUserRequest  = http.CreateUserRequest
	LoginRequest       = http.LoginRequest
	CreateStoreRequest = http.CreateStoreRequest
)
