package controllers

import (
	"net/http"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InventoryController struct {
	inventoryService *services.InventoryService
}

// NewInventoryController creates a new inventory controller instance
func NewInventoryController() *InventoryController {
	return &InventoryController{
		inventoryService: services.NewInventoryService(),
	}
}

// GetAllInventory handles GET request to retrieve all inventory records
func (ctrl *InventoryController) GetAllInventory(c *gin.Context) {
	// Check for query parameters
	shopID := c.Query("shop_id")
	productID := c.Query("product_id")
	lowStock := c.Query("low_stock")

	var inventory []models.Inventory
	var err error

	if shopID != "" {
		id, parseErr := strconv.ParseUint(shopID, 10, 32)
		if parseErr != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shop ID", parseErr)
			return
		}
		inventory, err = ctrl.inventoryService.GetInventoryByShop(uint(id))
	} else if productID != "" {
		id, parseErr := strconv.ParseUint(productID, 10, 32)
		if parseErr != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", parseErr)
			return
		}
		inventory, err = ctrl.inventoryService.GetInventoryByProduct(uint(id))
	} else if lowStock == "true" {
		inventory, err = ctrl.inventoryService.GetLowStockItems()
	} else {
		inventory, err = ctrl.inventoryService.GetAllInventory()
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch inventory", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Inventory retrieved successfully", inventory)
}

// GetInventoryByID handles GET request to retrieve an inventory record by ID
func (ctrl *InventoryController) GetInventoryByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err)
		return
	}

	inventory, err := ctrl.inventoryService.GetInventoryByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Inventory record not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Inventory retrieved successfully", inventory)
}

// CreateInventory handles POST request to create a new inventory record
func (ctrl *InventoryController) CreateInventory(c *gin.Context) {
	var inventory models.Inventory
	if err := c.ShouldBindJSON(&inventory); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := ctrl.inventoryService.CreateInventory(&inventory); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create inventory", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Inventory created successfully", inventory)
}

// UpdateInventory handles PUT request to update an inventory record
func (ctrl *InventoryController) UpdateInventory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	inventory, err := ctrl.inventoryService.UpdateInventory(uint(id), updates)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update inventory", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Inventory updated successfully", inventory)
}

// UpdateStock handles PATCH request to update stock quantity
func (ctrl *InventoryController) UpdateStock(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err)
		return
	}

	var request struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	inventory, err := ctrl.inventoryService.UpdateStock(uint(id), request.Quantity)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update stock", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Stock updated successfully", inventory)
}

// DeleteInventory handles DELETE request to delete an inventory record
func (ctrl *InventoryController) DeleteInventory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err)
		return
	}

	if err := ctrl.inventoryService.DeleteInventory(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to delete inventory", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Inventory deleted successfully", nil)
}

