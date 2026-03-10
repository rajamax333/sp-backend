package controllers

import (
	"net/http"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ShopController struct {
	shopService *services.ShopService
}

// NewShopController creates a new shop controller instance
func NewShopController() *ShopController {
	return &ShopController{
		shopService: services.NewShopService(),
	}
}

// GetAllShops handles GET request to retrieve all shops
func (ctrl *ShopController) GetAllShops(c *gin.Context) {
	shops, err := ctrl.shopService.GetAllShops()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch shops", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shops retrieved successfully", shops)
}

// GetShopByID handles GET request to retrieve a shop by ID
func (ctrl *ShopController) GetShopByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	shop, err := ctrl.shopService.GetShopByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Shop not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shop retrieved successfully", shop)
}

// CreateShop handles POST request to create a new shop
func (ctrl *ShopController) CreateShop(c *gin.Context) {
	var shop models.Shop
	if err := c.ShouldBindJSON(&shop); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := ctrl.shopService.CreateShop(&shop); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create shop", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Shop created successfully", shop)
}

// UpdateShop handles PUT request to update a shop
func (ctrl *ShopController) UpdateShop(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	shop, err := ctrl.shopService.UpdateShop(uint(id), updates)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update shop", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shop updated successfully", shop)
}

// DeleteShop handles DELETE request to delete a shop
func (ctrl *ShopController) DeleteShop(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", err)
		return
	}

	if err := ctrl.shopService.DeleteShop(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to delete shop", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shop deleted successfully", nil)
}

