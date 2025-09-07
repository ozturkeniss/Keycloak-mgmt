package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"keycloak-microservices/internal/auth"
	"keycloak-microservices/internal/config"
	"keycloak-microservices/internal/database"
	"keycloak-microservices/internal/payment"
)

func main() {
	// Config'i yükle
	cfg := config.Load()
	
	// Port'u environment'tan al
	if port := os.Getenv("PAYMENT_SERVICE_PORT"); port != "" {
		cfg.Server.Port = port
	} else {
		cfg.Server.Port = "8083"
	}

	// Logger'ı ayarla
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// Database bağlantısı
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&payment.Payment{}, &payment.PaymentItem{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Redis bağlantısı
	redisClient, err := database.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	// Keycloak auth
	keycloakAuth := auth.NewKeycloakAuth(&cfg.Keycloak)

	// Repositories, Services ve Handlers
	paymentRepo := payment.NewRepository(db)
	paymentService := payment.NewService(paymentRepo, redisClient)
	paymentHandler := payment.NewHandler(paymentService)

	// Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "payment-service"})
	})

	// Auth middleware
	authMiddleware := keycloakAuth.AuthMiddleware()
	adminMiddleware := keycloakAuth.RequireRole("admin")

	// Routes
	paymentHandler.RegisterRoutes(r, authMiddleware, adminMiddleware)

	logrus.Infof("Payment Service starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
