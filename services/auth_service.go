package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
	"sp-shop-be/utils"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *database.UserRepository
}

// NewAuthService creates a new authentication service instance
func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: database.NewUserRepository(),
	}
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	User    *models.User `json:"user"`
	Message string       `json:"message"`
}

// Login authenticates a user with email and password
func (s *AuthService) Login(email, password string) (*LoginResponse, error) {
	// Validate input - check for empty credentials
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)

	if email == "" {
		return nil, errors.New("email is required")
	}

	if password == "" {
		return nil, errors.New("password is required")
	}

	// Find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("authentication failed")
	}

	// Check if account is active
	if !user.IsActive {
		return nil, errors.New("account is inactive or locked")
	}

	// Compare password with stored hash
	if err := utils.ComparePassword(user.PasswordHash, password); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Update last login timestamp
	now := time.Now()
	updates := map[string]interface{}{
		"last_login": now,
	}
	
	if err := s.userRepo.Update(user.ID, updates); err != nil {
		// Log the error but don't fail the login
		// In production, you might want to log this properly
	}

	// Update the user object with the new last login time
	user.LastLogin = &now

	return &LoginResponse{
		User:    user,
		Message: "Login successful",
	}, nil
}

