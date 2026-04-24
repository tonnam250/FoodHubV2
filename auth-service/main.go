package main

import (
	"auth-service/utils"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type UserLogin struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	Username string    `gorm:"unique;not null"`
	Email    string    `gorm:"unique;not null"`
	Password string    `gorm:"not null"`
}

type UserRegister struct {
	Name     string `json:"name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

var db *gorm.DB

func main() {
	initDB()
	db.AutoMigrate(&UserLogin{})

	r := gin.Default()

	r.POST("/register", func(c *gin.Context) {
		var req UserRegister
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Hash Password
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

		newUser := UserLogin{
			ID:       uuid.New(),
			Username: req.Username,
			Email:    req.Email,
			Password: string(hashedPassword),
		}

		// บันทึกเข้า Auth DB
		if err := db.Create(&newUser).Error; err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Username or Email already exists"})
			return
		}

		// 3. ส่งข้อมูลไป RabbitMQ เพื่อให้ User Service สร้าง Profile
		err := publishUserCreated(newUser.ID, req.Name, req.Phone, req.Email, req.Username)
		if err != nil {
			fmt.Println("RabbitMQ Error:", err)
			// หมายเหตุ: ในระบบจริงควรมีระบบ Retry ถ้าส่งไม่สำเร็จ
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully!",
			"user_id": newUser.ID,
		})
	})

	r.POST("/login", func(c *gin.Context) {
		var input struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		c.ShouldBindJSON(&input)

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอก Username และ Password"})
			return
		}

		var user UserLogin
		if err := db.Where("username = ?", input.Username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Username หรือ Password ไม่ถูกต้อง"})
			return
		}

		err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Username หรือ Password ไม่ถูกต้อง"})
			return
		}

		token, err := utils.GenerateJWT(user.ID) // อย่าลืมสร้างฟังก์ชันนี้ใน utils นะครับ
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "สร้าง Token ไม่สำเร็จ"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"token":   token,
		})
	})

	r.Run(":3005")
}

func initDB() {

	cb := utils.NewCircuitBreaker()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))
	log.Println(dsn)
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
