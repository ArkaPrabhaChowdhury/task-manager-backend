package main

import (
	"log"
	"os"
	"strings"

	"task-manager-backend/config"
	"task-manager-backend/routes"
	"task-manager-backend/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Connect to Database
	config.ConnectDB()

	// Initialize SSE Broker
	utils.InitSSE()

	// Ensure uploads directory exists
	os.MkdirAll("uploads", os.ModePerm)

	// Setup Router
	router := gin.Default()

	// Serve static files for uploads
	router.Static("/uploads", "./uploads")
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = getAllowedOrigins()
	config.AllowCredentials = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Routes
	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.Run(":" + port)
}

func getAllowedOrigins() []string {
	origins := []string{"http://localhost:3000"}
	configuredOrigins := os.Getenv("ALLOWED_ORIGINS")

	if configuredOrigins == "" {
		return origins
	}

	for _, origin := range strings.Split(configuredOrigins, ",") {
		trimmedOrigin := strings.TrimSpace(origin)
		if trimmedOrigin != "" {
			origins = append(origins, trimmedOrigin)
		}
	}

	return origins
}
