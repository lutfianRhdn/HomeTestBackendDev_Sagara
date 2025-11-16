package main

import (
	"log"

	_ "HomeTestBackendDev_Sagara/docs"
	"HomeTestBackendDev_Sagara/src/config"
	"HomeTestBackendDev_Sagara/src/routes"
)

// @title           HomeTestBackendDev_Sagara API
// @version         1.0
// @description     Field Booking and Payment Management API with MVC architecture
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT
// @license.url   https://choosealicense.com/licenses/mit/

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := config.InitDB(cfg)

	// Auto migrate database models
	config.AutoMigrate(db)

	// Setup router
	router := routes.SetupRouter(db)

	// Start server
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
