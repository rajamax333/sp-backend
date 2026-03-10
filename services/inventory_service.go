package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
	"time"
)

type InventoryService struct {
	repo *database.InventoryRepository
}

// NewInventoryService creates a new inventory service instance
func NewInventoryService() *InventoryService {
	return &InventoryService{
		repo: database.NewInventoryRepository(),
	}
}

// GetAllInventory retrieves all inventory records
func (s *InventoryService) GetAllInventory() ([]models.Inventory, error) {
	return s.repo.FindAll()
}

// GetInventoryByID retrieves an inventory record by ID
func (s *InventoryService) GetInventoryByID(id uint) (*models.Inventory, error) {
	if id == 0 {
		return nil, errors.New("invalid inventory ID")
	}

	inventory, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("inventory record not found")
	}
	return inventory, nil
}

// GetInventoryByShop retrieves inventory for a specific shop
func (s *InventoryService) GetInventoryByShop(shopID uint) ([]models.Inventory, error) {
	if shopID == 0 {
		return nil, errors.New("invalid shop ID")
	}
	return s.repo.FindByShop(shopID)
}

// GetInventoryByProduct retrieves inventory for a specific product
func (s *InventoryService) GetInventoryByProduct(productID uint) ([]models.Inventory, error) {
	if productID == 0 {
		return nil, errors.New("invalid product ID")
	}
	return s.repo.FindByProduct(productID)
}

// GetLowStockItems retrieves items with quantity below reorder level
func (s *InventoryService) GetLowStockItems() ([]models.Inventory, error) {
	return s.repo.FindLowStock()
}

// CreateInventory creates a new inventory record
func (s *InventoryService) CreateInventory(inventory *models.Inventory) error {
	// Business logic: Validate inventory data
	if inventory.ProductID == 0 {
		return errors.New("product ID is required")
	}
	if inventory.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}

	return s.repo.Create(inventory)
}

// UpdateInventory updates an inventory record
func (s *InventoryService) UpdateInventory(id uint, updates map[string]interface{}) (*models.Inventory, error) {
	// Business logic: Check if inventory exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("inventory record not found")
	}

	// Business logic: Validate quantity if being updated
	if qty, ok := updates["quantity"].(int); ok && qty < 0 {
		return nil, errors.New("quantity cannot be negative")
	}

	// Update via repository
	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

// UpdateStock updates the quantity and sets last_restocked timestamp
func (s *InventoryService) UpdateStock(id uint, quantity int) (*models.Inventory, error) {
	// Business logic: Validate quantity
	if quantity < 0 {
		return nil, errors.New("quantity cannot be negative")
	}

	// Business logic: Check if inventory exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("inventory record not found")
	}

	// Business logic: Prepare updates with timestamp
	now := time.Now()
	updates := map[string]interface{}{
		"quantity":       quantity,
		"last_restocked": &now,
	}

	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

// DeleteInventory deletes an inventory record
func (s *InventoryService) DeleteInventory(id uint) error {
	// Business logic: Check if inventory exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("inventory record not found")
	}

	return s.repo.Delete(id)
}
