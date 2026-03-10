package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

type ProductService struct {
	repo      *database.ProductRepository
	brandRepo *database.BrandRepository
}

// NewProductService creates a new product service instance
func NewProductService() *ProductService {
	return &ProductService{
		repo:      database.NewProductRepository(),
		brandRepo: database.NewBrandRepository(),
	}
}

// GetAllProducts retrieves all products from the database
func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	// Business logic: Just fetch all products
	return s.repo.FindAll()
}

// GetProductByID retrieves a product by ID
func (s *ProductService) GetProductByID(id uint) (*models.Product, error) {
	// Business logic: Validate ID and fetch product
	if id == 0 {
		return nil, errors.New("invalid product ID")
	}

	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("product not found")
	}
	return product, nil
}

// GetProductsByBrand retrieves products by brand
func (s *ProductService) GetProductsByBrand(brand string) ([]models.Product, error) {
	// Business logic: Validate brand and fetch
	if brand == "" {
		return nil, errors.New("brand cannot be empty")
	}
	return s.repo.FindByBrand(brand)
}

// GetProductsByCategory retrieves products by category
func (s *ProductService) GetProductsByCategory(category string) ([]models.Product, error) {
	// Business logic: Validate category and fetch
	if category == "" {
		return nil, errors.New("category cannot be empty")
	}
	return s.repo.FindByCategory(category)
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(product *models.Product) error {
	// Business logic: Validate product data
	// Note: product_name is auto-generated in controller if not provided
	if product.BrandID == 0 {
		return errors.New("brand_id is required")
	}

	// Validate that brand exists
	brandExists, err := s.brandRepo.Exists(product.BrandID)
	if err != nil {
		return err
	}
	if !brandExists {
		return errors.New("brand not found")
	}

	if product.Category == "" {
		return errors.New("category is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	// Create product via repository
	return s.repo.Create(product)
}

// UpdateProduct updates a product
func (s *ProductService) UpdateProduct(id uint, updates map[string]interface{}) (*models.Product, error) {
	// Business logic: Check if product exists
	exists, err := s.repo.Exists(id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("product not found")
	}

	// Business logic: Validate updates
	if price, ok := updates["price"].(float64); ok && price <= 0 {
		return nil, errors.New("price must be greater than 0")
	}

	// Update via repository
	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	// Fetch updated product
	return s.repo.FindByID(id)
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(id uint) error {
	// Business logic: Check if product exists before deleting
	exists, err := s.repo.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("product not found")
	}

	// Delete via repository
	return s.repo.Delete(id)
}
