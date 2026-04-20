package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"auth-service/utils"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	cb := utils.NewCircuitBreaker()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))

	for {
		_, err := cb.Execute(func() (any, error) {
			var errConn error
			DB, errConn = gorm.Open(postgres.Open(dsn), &gorm.Config{})
			return DB, errConn
		})

		if err != nil {
			log.Printf("DB Connection failed (Circuit Breaker): %v. Retrying in 2s...", err)
			time.Sleep(2 * time.Second)
			continue
		}

		log.Println("✅ Database connected successfully!")
		return
	}
}
