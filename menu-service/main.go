package main

import (
	"fmt"
	"log"
	"menu-service/utils"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type MenuItem struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var db *gorm.DB

func main() {
	initDB()
	db.AutoMigrate(&MenuItem{})

	r := gin.Default()

	r.POST("/menu", func(c *gin.Context) {
		var menu MenuItem

		//รับ JSON
		if err := c.ShouldBindJSON(&menu); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			fmt.Println(err)
			return
		}

		// บันทึกลง db และถ้ามี error จะไม่ส่ง message ไป queue
		result := db.Create(&menu)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		publishMenuCreated(menu.ID, menu.Price)

		c.JSON(http.StatusCreated, gin.H{
			"message": "Menu added!",
			"data":    menu,
		})
	})

	r.GET("/menu", func(c *gin.Context) {
		var menus []MenuItem

		if err := db.Order("id ASC").Find(&menus).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": menus,
		})
	})

	r.PUT("/menu/:id", func(c *gin.Context) {
		id := c.Param("id")
		var menu MenuItem

		// Find menu
		if err := db.First(&menu, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		// Recieve New Data
		if err := c.ShouldBindJSON(&menu); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Save to DB
		db.Save(&menu)

		c.JSON(http.StatusOK, gin.H{
			"message": "แก้ไขข้อมูลสำเร็จ",
			"data":    menu,
		})
	})

	r.DELETE("/menu/:id", func(c *gin.Context) {
		id := c.Param("id")

		if err := db.Delete(&MenuItem{}, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ลบข้อมูลไม่สำเร็จ"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "ลบเมนู ID: " + id + " เรียบร้อยแล้ว"})
	})

	r.Run(":3002")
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
