package main

import (
	"log"
	"os"

	"auth-service/config"
	"auth-service/handlers"
	"auth-service/models"

	"github.com/gin-gonic/gin"
)

func main() {
	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	config.InitDB()
	if err := config.DB.AutoMigrate(&models.UserLogin{}); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	if err := r.Run(":3005"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
