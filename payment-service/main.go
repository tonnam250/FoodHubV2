package main

import (
	"fmt"
	"log"
	"os"
	"payment-service/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Payment struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID       uuid.UUID `gorm:"type:uuid;index" json:"order_id"`
	Amount        int       `json:"amount"`
	Status        string    `json:"status"`
	TransactionID string    `json:"transaction_id"`
	CreatedAt     time.Time `json:"created_at"`
}

var db *gorm.DB

func main() {

	initDB()
	db.AutoMigrate(&Payment{})

	go initRabbitMQConsumer()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "payment service is up and running"})
	})

	fmt.Println("💳 Payment Service is starting on port 3004...")

	if err := r.Run(":3004"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}

	r.Run(":3004")
}

func initDB() {

	cb := utils.NewCircuitBreaker()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))

	for {
		_, err := cb.Execute(func() (any, error) {
			var errConn error
			db, errConn = gorm.Open(postgres.Open(dsn), &gorm.Config{})
			return db, errConn
		})

		if err != nil {
			// ถ้าพัง (วงจร Open หรือ Error จาก DB) ให้รอแล้ววนลูปใหม่
			log.Printf("DB Connection failed (Circuit Breaker): %v. Retrying in 2s...", err)
			time.Sleep(2 * time.Second)
			continue
		}

		log.Println("✅ Database connected successfully!")
		break
	}
}
