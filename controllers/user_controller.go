package controllers

import (
	"net/http"
	"sp-shop-be/models"
	"sp-shop-be/services"
	"sp-shop-be/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *services.UserService
}

// NewUserController creates a new user controller instance
func NewUserController() *UserController {
	return &UserController{
		userService: services.NewUserService(),
	}
}

// GetAllUsers handles GET request to retrieve all users
func (ctrl *UserController) GetAllUsers(c *gin.Context) {
	users, err := ctrl.userService.GetAllUsers()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch users", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// GetUserByID handles GET request to retrieve a user by ID
func (ctrl *UserController) GetUserByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	user, err := ctrl.userService.GetUserByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// CreateUser handles POST request to create a new user
func (ctrl *UserController) CreateUser(c *gin.Context) {
	// Use a separate struct for request body that includes password
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Role     string `json:"role"`
		IsActive *bool  `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Hash the password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}

	// Create user model
	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         req.Role,
	}

	// Set IsActive (default to true if not provided)
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	} else {
		user.IsActive = true
	}

	// Set default role if not provided
	if user.Role == "" {
		user.Role = "user"
	}

	if err := ctrl.userService.CreateUser(user); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create user", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User created successfully", user)
}

// UpdateUser handles PUT request to update a user
func (ctrl *UserController) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// If password is being updated, hash it first
	if password, ok := updates["password"].(string); ok {
		if password != "" {
			hashedPassword, err := utils.HashPassword(password)
			if err != nil {
				utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
				return
			}
			// Replace password with password_hash
			delete(updates, "password")
			updates["password_hash"] = hashedPassword
		} else {
			// Remove empty password from updates
			delete(updates, "password")
		}
	}

	user, err := ctrl.userService.UpdateUser(uint(id), updates)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update user", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", user)
}

// DeleteUser handles DELETE request to delete a user
func (ctrl *UserController) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	if err := ctrl.userService.DeleteUser(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Failed to delete user", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}
