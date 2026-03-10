package services

import (
	"errors"
	"sp-shop-be/database"
	"sp-shop-be/models"
)

type ShopProductService struct {
	repo        *database.ShopProductRepository
	shopRepo    *database.ShopRepository
	productRepo *database.ProductRepository
}

// NewShopProductService creates a new shop product service instance
func NewShopProductService() *ShopProductService {
	return &ShopProductService{
		repo:        database.NewShopProductRepository(),
		shopRepo:    database.NewShopRepository(),
		productRepo: database.NewProductRepository(),
	}
}

// GetProductsByShop retrieves all products for a specific shop
func (s *ShopProductService) GetProductsByShop(shopID uint) ([]models.Product, error) {
	// Business logic: Validate shop ID
	if shopID == 0 {
		return nil, errors.New("invalid shop ID")
	}

	return s.repo.FindProductsByShop(shopID)
}

// GetShopsByProduct retrieves all shops that sell a specific product
func (s *ShopProductService) GetShopsByProduct(productID uint) ([]models.Shop, error) {
	// Business logic: Validate product ID
	if productID == 0 {
		return nil, errors.New("invalid product ID")
	}

	return s.repo.FindShopsByProduct(productID)
}

// AddProductToShop adds a product to a shop
func (s *ShopProductService) AddProductToShop(shopID, productID uint) error {
	// Business logic: Validate IDs
	if shopID == 0 || productID == 0 {
		return errors.New("invalid shop or product ID")
	}

	// Business logic: Check if shop exists
	shopExists, err := s.shopRepo.Exists(shopID)
	if err != nil {
		return err
	}
	if !shopExists {
		return errors.New("shop not found")
	}

	// Business logic: Check if product exists
	productExists, err := s.productRepo.Exists(productID)
	if err != nil {
		return err
	}
	if !productExists {
		return errors.New("product not found")
	}

	// Business logic: Check if relationship already exists
	exists, err := s.repo.ExistsByShopAndProduct(shopID, productID)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("product already added to this shop")
	}

	// Create relationship
	shopProduct := &models.ShopProduct{
		ShopID:    shopID,
		ProductID: productID,
	}

	return s.repo.Create(shopProduct)
}

// RemoveProductFromShop removes a product from a shop
func (s *ShopProductService) RemoveProductFromShop(shopID, productID uint) error {
	// Business logic: Validate IDs
	if shopID == 0 || productID == 0 {
		return errors.New("invalid shop or product ID")
	}

	// Business logic: Check if relationship exists
	exists, err := s.repo.ExistsByShopAndProduct(shopID, productID)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("product not found in this shop")
	}

	return s.repo.Delete(shopID, productID)
}

// GetAllShopProducts retrieves all shop-product relationships
func (s *ShopProductService) GetAllShopProducts() ([]models.ShopProduct, error) {
	return s.repo.FindAll()
}
