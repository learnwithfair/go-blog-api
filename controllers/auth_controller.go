package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/learnwithfair/blog-api/dto"
	"github.com/learnwithfair/blog-api/pkg/response"
	"github.com/learnwithfair/blog-api/services"
	"github.com/learnwithfair/blog-api/utils"
)

type AuthController struct {
	authService services.AuthService
}

func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, utils.FormatValidationError(err))
		return
	}

	result, err := ctrl.authService.Register(&req)
	if err != nil {
		if err.Error() == "email already in use" {
			response.Error(c, http.StatusConflict, err.Error())
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, http.StatusCreated, "registration successful", result)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, utils.FormatValidationError(err))
		return
	}

	result, err := ctrl.authService.Login(&req)
	if err != nil {
		if err.Error() == "invalid credentials" {
			response.Unauthorized(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, http.StatusOK, "login successful", result)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	// JWT is stateless; logout is handled client-side by discarding the token.
	response.Success(c, http.StatusOK, "logout successful", nil)
}
