package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

type ShopService struct {
	repo *database.ShopRepository
}

// NewShopService creates a new shop service instance
func NewShopService() *ShopService {
	return &ShopService{
		repo: database.NewShopRepository(),
	}
}

// GetAllShops retrieves all shops from the database
func (s *ShopService) GetAllShops() ([]models.Shop, error) {
	return s.repo.FindAll()
}

// GetShopByID retrieves a shop by ID
func (s *ShopService) GetShopByID(id uint) (*models.Shop, error) {
	if id == 0 {
		return nil, errors.New("invalid shop ID")
	}

	shop, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("shop not found")
	}
	return shop, nil
}

// CreateShop creates a new shop
func (s *ShopService) CreateShop(shop *models.Shop) error {
	// Business logic: Validate shop data
	if shop.ShopName == "" {
		return errors.New("shop name is required")
	}
	if shop.Address == "" {
		return errors.New("address is required")
	}

	return s.repo.Create(shop)
}

// UpdateShop updates a shop
func (s *ShopService) UpdateShop(id uint, updates map[string]interface{}) (*models.Shop, error) {
	// Business logic: Check if shop exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("shop not found")
	}

	// Update via repository
	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

// DeleteShop deletes a shop
func (s *ShopService) DeleteShop(id uint) error {
	// Business logic: Check if shop exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("shop not found")
	}

	return s.repo.Delete(id)
}
