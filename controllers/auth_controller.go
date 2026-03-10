package controllers

import (
	"net/http"
	"sp-shop-be/services"
	"sp-shop-be/utils"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *services.AuthService
}

// NewAuthController creates a new authentication controller instance
func NewAuthController() *AuthController {
	return &AuthController{
		authService: services.NewAuthService(),
	}
}

// Login handles POST request for user authentication
func (ctrl *AuthController) Login(c *gin.Context) {
	var loginReq services.LoginRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Attempt login
	response, err := ctrl.authService.Login(loginReq.Email, loginReq.Password)
	if err != nil {
		// Return 401 Unauthorized for authentication failures
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication failed", err)
		return
	}

	// Return success response with user data (password hash is excluded via json:"-" tag)
	utils.SuccessResponse(c, http.StatusOK, response.Message, response.User)
}

