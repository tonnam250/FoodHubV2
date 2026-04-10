package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"user-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name     string
	Username string `gorm:"unique"`
	Email    string `gorm:"unique"`
	Phone    string `gorm:"unique"`
}

var db *gorm.DB

func main() {
	// Connect DB
	initDB()
	db.AutoMigrate(&User{})

	// Connect Gin
	r := gin.Default()

	go initRabbitMQConsumer()

	// 2. เปลี่ยน API ให้เป็นการดึงข้อมูลโปรไฟล์แทน
	r.GET("/profile/:id", func(c *gin.Context) {
		id := c.Param("id")
		var user User
		if err := db.First(&user, "id = ?", id).Error; err != nil {
			c.JSON(404, gin.H{"error": "User not found"})
			return
		}
		c.JSON(200, user)
	})

	r.GET("/users", func(c *gin.Context) {
		var users []User

		if err := db.Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": users,
		})
	})

	r.Run(":3001")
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
