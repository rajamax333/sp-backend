package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
	"strings"
)

type BrandService struct {
	repo *database.BrandRepository
}

// NewBrandService creates a new brand service instance
func NewBrandService() *BrandService {
	return &BrandService{
		repo: database.NewBrandRepository(),
	}
}

// GetAllBrands retrieves all brands from the database
func (s *BrandService) GetAllBrands() ([]models.Brand, error) {
	return s.repo.FindAll()
}

// GetActiveBrands retrieves all active brands
func (s *BrandService) GetActiveBrands() ([]models.Brand, error) {
	return s.repo.FindActive()
}

// GetBrandByID retrieves a brand by ID
func (s *BrandService) GetBrandByID(id uint) (*models.Brand, error) {
	if id == 0 {
		return nil, errors.New("invalid brand ID")
	}

	brand, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("brand not found")
	}
	return brand, nil
}

// GetBrandByName retrieves a brand by name
func (s *BrandService) GetBrandByName(name string) (*models.Brand, error) {
	if name == "" {
		return nil, errors.New("brand name cannot be empty")
	}

	brand, err := s.repo.FindByName(name)
	if err != nil {
		return nil, errors.New("brand not found")
	}
	return brand, nil
}

// CreateBrand creates a new brand
func (s *BrandService) CreateBrand(brand *models.Brand) error {
	// Validate brand data
	if brand.Name == "" {
		return errors.New("brand name is required")
	}

	// Trim and validate name
	brand.Name = strings.TrimSpace(brand.Name)
	if len(brand.Name) < 2 {
		return errors.New("brand name must be at least 2 characters")
	}

	// Check if brand already exists
	exists, err := s.repo.ExistsByName(brand.Name)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("brand with this name already exists")
	}

	// Set default is_active to true if not specified
	if !brand.IsActive {
		brand.IsActive = true
	}

	return s.repo.Create(brand)
}

// UpdateBrand updates a brand
func (s *BrandService) UpdateBrand(id uint, updates map[string]interface{}) (*models.Brand, error) {
	// Check if brand exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("brand not found")
	}

	// Validate name if being updated
	if name, ok := updates["name"].(string); ok {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, errors.New("brand name cannot be empty")
		}
		if len(name) < 2 {
			return nil, errors.New("brand name must be at least 2 characters")
		}

		// Check if another brand with this name exists
		existingBrand, _ := s.repo.FindByName(name)
		if existingBrand != nil && existingBrand.ID != id {
			return nil, errors.New("brand with this name already exists")
		}

		updates["name"] = name
	}

	// Update via repository
	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	// Fetch updated brand
	return s.repo.FindByID(id)
}

// DeleteBrand soft deletes a brand (sets is_active to false)
func (s *BrandService) DeleteBrand(id uint) error {
	// Check if brand exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("brand not found")
	}

	return s.repo.Delete(id)
}

// HardDeleteBrand permanently deletes a brand
func (s *BrandService) HardDeleteBrand(id uint) error {
	// Check if brand exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("brand not found")
	}

	return s.repo.HardDelete(id)
}

