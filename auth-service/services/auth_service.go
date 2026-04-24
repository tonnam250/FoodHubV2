package services

import (
	"errors"
	"fmt"
	"os"
	"time"

	"auth-service/config"
	"auth-service/messaging"
	"auth-service/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUserExists         = errors.New("username or email already exists")
	ErrInvalidCredentials = errors.New("invalid username or password")
)

// Register hashes the password, saves the user, and fires an event.
// Returns the created user ID so the handler can include it in the response.
func Register(req models.RegisterRequest) (uuid.UUID, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, fmt.Errorf("hash password: %w", err)
	}

	newUser := models.UserLogin{
		ID:       uuid.New(),
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&newUser).Error; err != nil {
		return uuid.Nil, ErrUserExists
	}

	// Publish event so user-service can create the profile.
	// We don't fail the request if this errors — the user is saved;
	// in production we'd push to an outbox table and retry asynchronously.
	if err := messaging.PublishUserCreated(newUser.ID, req.Name, req.Phone, req.Email, req.Username); err != nil {
		fmt.Printf("WARN: failed to publish user_registered event: %v\n", err)
	}

	return newUser.ID, nil
}

// Login verifies credentials and returns a signed JWT on success.
func Login(req models.LoginRequest) (models.LoginResponse, error) {
	var user models.UserLogin
	err := config.DB.Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.LoginResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.LoginResponse{}, fmt.Errorf("query user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return models.LoginResponse{}, ErrInvalidCredentials
	}

	token, err := generateJWT(user.ID, user.Username)
	if err != nil {
		return models.LoginResponse{}, fmt.Errorf("generate jwt: %w", err)
	}

	return models.LoginResponse{Token: token, UserID: user.ID}, nil
}

// generateJWT signs a token valid for 24 hours.
// The JWT_SECRET env var must be set — panic at startup if missing.
func generateJWT(userID uuid.UUID, username string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET not configured")
	}

	claims := jwt.MapClaims{
		"user_id":  userID.String(),
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
