package controllers

import (
	"net/http"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ShopProductController struct {
	shopProductService *services.ShopProductService
}

// NewShopProductController creates a new shop product controller instance
func NewShopProductController() *ShopProductController {
	return &ShopProductController{
		shopProductService: services.NewShopProductService(),
	}
}

// GetProductsByShop handles GET request to retrieve all products for a shop
func (ctrl *ShopProductController) GetProductsByShop(c *gin.Context) {
	shopID, err := strconv.ParseUint(c.Param("shopId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	products, err := ctrl.shopProductService.GetProductsByShop(uint(shopID))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products retrieved successfully", products)
}

// GetShopsByProduct handles GET request to retrieve all shops for a product
func (ctrl *ShopProductController) GetShopsByProduct(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("productId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	shops, err := ctrl.shopProductService.GetShopsByProduct(uint(productID))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch shops", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shops retrieved successfully", shops)
}

// AddProductToShop handles POST request to add a product to a shop
func (ctrl *ShopProductController) AddProductToShop(c *gin.Context) {
	shopID, err := strconv.ParseUint(c.Param("shopId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	productID, err := strconv.ParseUint(c.Param("productId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	if err := ctrl.shopProductService.AddProductToShop(uint(shopID), uint(productID)); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to add product to shop", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product added to shop successfully", nil)
}

// RemoveProductFromShop handles DELETE request to remove a product from a shop
func (ctrl *ShopProductController) RemoveProductFromShop(c *gin.Context) {
	shopID, err := strconv.ParseUint(c.Param("shopId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	productID, err := strconv.ParseUint(c.Param("productId"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	if err := ctrl.shopProductService.RemoveProductFromShop(uint(shopID), uint(productID)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to remove product from shop", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product removed from shop successfully", nil)
}

// GetAllShopProducts handles GET request to retrieve all shop-product relationships
func (ctrl *ShopProductController) GetAllShopProducts(c *gin.Context) {
	shopProducts, err := ctrl.shopProductService.GetAllShopProducts()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch shop products", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shop products retrieved successfully", shopProducts)
}

