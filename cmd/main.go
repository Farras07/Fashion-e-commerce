package main

import (
	"fmt"
	"log"

	"ecommerce/internal/infrastructure/persistence"
	"ecommerce/internal/presentation/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	defer fmt.Println("Server stopped.")

	// Load environment variables
	if err := godotenv.Load(".env.dev"); err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	// Initialize database
	if err := persistence.InitDB(); err != nil {
		log.Fatal("Failed to initialize database: ", err)
	}

	// Create Gin server
	server := gin.Default()

	// Register all routes
	routes.RegisterRoutes(server)

	// Start server
	if err := server.Run(":3000"); err != nil {
		fmt.Println("Error starting server: ", err)
		log.Fatal("Failed to start server: ", err)
	}
}
