package controllers

import (
	"net/http"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BrandController struct {
	brandService *services.BrandService
}

// NewBrandController creates a new brand controller instance
func NewBrandController() *BrandController {
	return &BrandController{
		brandService: services.NewBrandService(),
	}
}

// GetAllBrands handles GET request to retrieve all brands
func (ctrl *BrandController) GetAllBrands(c *gin.Context) {
	// Check for active filter
	activeOnly := c.Query("active")

	var brands []models.Brand
	var err error

	if activeOnly == "true" {
		brands, err = ctrl.brandService.GetActiveBrands()
	} else {
		brands, err = ctrl.brandService.GetAllBrands()
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch brands", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Brands retrieved successfully", brands)
}

// GetBrandByID handles GET request to retrieve a brand by ID
func (ctrl *BrandController) GetBrandByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid brand ID", err)
		return
	}

	brand, err := ctrl.brandService.GetBrandByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Brand not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Brand retrieved successfully", brand)
}

// CreateBrand handles POST request to create a new brand
func (ctrl *BrandController) CreateBrand(c *gin.Context) {
	var brand models.Brand
	if err := c.ShouldBindJSON(&brand); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := ctrl.brandService.CreateBrand(&brand); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create brand", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Brand created successfully", brand)
}

// UpdateBrand handles PUT request to update a brand
func (ctrl *BrandController) UpdateBrand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid brand ID", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	brand, err := ctrl.brandService.UpdateBrand(uint(id), updates)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update brand", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Brand updated successfully", brand)
}

// DeleteBrand handles DELETE request to soft delete a brand
func (ctrl *BrandController) DeleteBrand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid brand ID", err)
		return
	}

	if err := ctrl.brandService.DeleteBrand(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to delete brand", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Brand deleted successfully", nil)
}

// HardDeleteBrand handles DELETE request to permanently delete a brand
func (ctrl *BrandController) HardDeleteBrand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid brand ID", err)
		return
	}

	if err := ctrl.brandService.HardDeleteBrand(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to permanently delete brand", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Brand permanently deleted", nil)
}

