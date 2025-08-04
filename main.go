package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"test-go/api"
	"test-go/config"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	router := gin.Default()

	// Setup routes
	api.SetupRoutes(router)

	// Start server
	log.Printf("Starting Linux Control API server on %s", cfg.ListenAddr)
	if err := router.Run(cfg.ListenAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
