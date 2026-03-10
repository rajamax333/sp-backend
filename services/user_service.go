package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

type UserService struct {
	repo *database.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService() *UserService {
	return &UserService{
		repo: database.NewUserRepository(),
	}
}

// GetAllUsers retrieves all users from the database
func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}

	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// CreateUser creates a new user
func (s *UserService) CreateUser(user *models.User) error {
	// Business logic: Validate user data
	if user.Email == "" {
		return errors.New("email is required")
	}
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.PasswordHash == "" {
		return errors.New("password is required")
	}

	// Business logic: Check if email already exists
	exists, err := s.repo.ExistsByEmail(user.Email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("email already exists")
	}

	return s.repo.Create(user)
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(id uint, updates map[string]interface{}) (*models.User, error) {
	// Business logic: Check if user exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("user not found")
	}

	// Business logic: If email is being updated, check for duplicates
	if email, ok := updates["email"].(string); ok {
		emailExists, err := s.repo.ExistsByEmail(email)
		if err != nil {
			return nil, err
		}
		if emailExists {
			// Check if it's the same user
			existingUser, _ := s.repo.FindByEmail(email)
			if existingUser != nil && existingUser.ID != id {
				return nil, errors.New("email already exists")
			}
		}
	}

	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id uint) error {
	// Business logic: Check if user exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("user not found")
	}

	return s.repo.Delete(id)
}
