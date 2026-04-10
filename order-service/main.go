package main

import (
	"fmt"
	"log"
	"net/http"
	"order-service/utils"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Order struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID   `gorm:"type:uuid;not null" json:"user_id"`
	Items     []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	Total     int         `json:"total"`
	Status    string      `gorm:"default:'pending'" json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

type OrderItem struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	OrderID  uuid.UUID `gorm:"type:uuid" json:"order_id"`
	MenuID   uint      `json:"menu_id"`
	Quantity int       `json:"quantity"`
	SubTotal int       `json:"sub_total"`
}

var db *gorm.DB

func main() {
	// Connect DB
	initDB()
	db.AutoMigrate(&Order{}, &OrderItem{}, &MenuPrice{})

	go initRabbitMQConsumer()

	r := gin.Default()

	r.POST("/order", func(c *gin.Context) {
		var req struct {
			UserID uuid.UUID `json:"user_id"`
			Items  []struct {
				MenuID   uint `json:"menu_id"`
				Quantity int  `json:"quantity"`
			} `json:"items"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		orderID := uuid.New()
		var grandTotal int
		var orderItems []OrderItem

		// วนลูปเช็คราคาและคำนวณแต่ละรายการ
		for _, itemReq := range req.Items {
			var menuPrice MenuPrice
			if err := db.First(&menuPrice, "menu_id = ?", itemReq.MenuID).Error; err != nil {
				c.JSON(404, gin.H{"error": fmt.Sprintf("Menu ID %d not found", itemReq.MenuID)})
				return
			}

			subTotal := menuPrice.Price * itemReq.Quantity
			grandTotal += subTotal

			orderItems = append(orderItems, OrderItem{
				OrderID:  orderID,
				MenuID:   itemReq.MenuID,
				Quantity: itemReq.Quantity,
				SubTotal: subTotal,
			})
		}

		// สร้างก้อน Order หลัก
		order := Order{
			ID:        orderID,
			UserID:    req.UserID,
			Total:     grandTotal,
			Status:    "pending",
			CreatedAt: time.Now(),
			Items:     orderItems, // ใส่รายการย่อยเข้าไปด้วย
		}

		// บันทึกครั้งเดียว GORM จะจัดการบันทึกทั้ง Order และ OrderItems ให้เอง (Association)
		if err := db.Create(&order).Error; err != nil {
			c.JSON(500, gin.H{"error": "Failed to create order"})
			return
		}

		c.JSON(201, gin.H{"message": "Order Created!", "data": order})
	})

	r.GET("/order", func(c *gin.Context) {
		var orders []Order

		if err := db.Preload("Items").Find(&orders).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": orders,
		})
	})

	r.Run(":3003")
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
