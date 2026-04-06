package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// For Save to DB
type User struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name     string
	Username string `gorm:"unique"`
	Email    string `gorm:"unique"`
	Password string
}

// For Register
type UserRegister struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name" binding:"required"`
	Username string    `json:"username" binding:"required"`
	Email    string    `json:"email" binding:"required"`
	Password string    `json:"password" binding:"required"`
}

// For Respond send
type UserRespond struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
}

var db *gorm.DB

func main() {
	// Connect DB
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if port == "" {
		port = "5432" // ค่าเริ่มต้นของ Postgres
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database!")
	}

	db.AutoMigrate(&User{})

	// Connect Gin
	r := gin.Default()

	r.POST("/user", func(c *gin.Context) {
		var user UserRegister

		//Get Json Request & error handling
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			fmt.Println(err)
			return
		}

		//hashing password before save
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

		// New User To db
		newUser := User{
			ID:       uuid.New(),
			Name:     user.Name,
			Username: user.Username,
			Email:    user.Email,
			Password: string(hashedPassword),
		}

		// Response to show
		response := UserRespond{
			ID:       newUser.ID,
			Name:     user.Name,
			Username: user.Username,
			Email:    user.Email,
		}

		//Save Data
		if err := db.Create(&newUser).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user (Username/Email may already exist)"})
			fmt.Println(err)
			return
		}

		//Response Sending
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created!",
			"data":    response,
		})
	})

	r.Run(":3001")
}
