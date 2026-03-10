package controllers

import (
	"net/http"
	"sp-shop-be/database"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	productService *services.ProductService
	brandRepo      *database.BrandRepository
}

// NewProductController creates a new product controller instance
func NewProductController() *ProductController {
	return &ProductController{
		productService: services.NewProductService(),
		brandRepo:      database.NewBrandRepository(),
	}
}

// GetAllProducts handles GET request to retrieve all products
func (ctrl *ProductController) GetAllProducts(c *gin.Context) {
	// Check for query parameters
	brand := c.Query("brand")
	category := c.Query("category")

	var products []models.Product
	var err error

	if brand != "" {
		products, err = ctrl.productService.GetProductsByBrand(brand)
	} else if category != "" {
		products, err = ctrl.productService.GetProductsByCategory(category)
	} else {
		products, err = ctrl.productService.GetAllProducts()
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products retrieved successfully", products)
}

// GetProductByID handles GET request to retrieve a product by ID
func (ctrl *ProductController) GetProductByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	product, err := ctrl.productService.GetProductByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

// CreateProduct handles POST request to create a new product
func (ctrl *ProductController) CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Auto-generate product_name from brand and category if not provided
	if product.ProductName == "" && product.BrandID != 0 {
		// Fetch brand to get the name
		brand, err := ctrl.brandRepo.FindByID(product.BrandID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Brand not found", err)
			return
		}

		categoryName := "Full Cream Milk"
		if product.Category == "SM" {
			categoryName = "Standardized Milk"
		}
		product.ProductName = brand.Name + " " + categoryName
	}

	if err := ctrl.productService.CreateProduct(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create product", err)
		return
	}

	// Reload product with brand relationship
	createdProduct, _ := ctrl.productService.GetProductByID(product.ID)
	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully", createdProduct)
}

// UpdateProduct handles PUT request to update a product
func (ctrl *ProductController) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Auto-generate product_name if brand_id or category is being updated
	if (updates["brand_id"] != nil || updates["category"] != nil) && updates["product_name"] == nil {
		// Get current product to access existing values
		currentProduct, err := ctrl.productService.GetProductByID(uint(id))
		if err != nil {
			utils.ErrorResponse(c, http.StatusNotFound, "Product not found", err)
			return
		}

		// Use updated brand_id or fall back to current
		brandID := currentProduct.BrandID
		if updates["brand_id"] != nil {
			// Handle both float64 (from JSON) and uint
			switch v := updates["brand_id"].(type) {
			case float64:
				brandID = uint(v)
			case uint:
				brandID = v
			}
		}

		// Fetch brand name
		brand, err := ctrl.brandRepo.FindByID(brandID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Brand not found", err)
			return
		}

		category := currentProduct.Category
		if updates["category"] != nil {
			category = updates["category"].(string)
		}

		// Generate product name
		categoryName := "Full Cream Milk"
		if category == "SM" {
			categoryName = "Standardized Milk"
		}
		updates["product_name"] = brand.Name + " " + categoryName
	}

	product, err := ctrl.productService.UpdateProduct(uint(id), updates)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update product", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product updated successfully", product)
}

// DeleteProduct handles DELETE request to delete a product
func (ctrl *ProductController) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	if err := ctrl.productService.DeleteProduct(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to delete product", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product deleted successfully", nil)
}
