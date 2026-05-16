package controllers

import (
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/learnwithfair/blog-api/dto"
	"github.com/learnwithfair/blog-api/middleware"
	"github.com/learnwithfair/blog-api/pkg/response"
	"github.com/learnwithfair/blog-api/services"
	"github.com/learnwithfair/blog-api/utils"
)

type BlogController struct {
	blogService services.BlogService
}

func NewBlogController(blogService services.BlogService) *BlogController {
	return &BlogController{blogService: blogService}
}

func (ctrl *BlogController) Create(c *gin.Context) {
	var req dto.CreateBlogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, utils.FormatValidationError(err))
		return
	}

	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	blog, err := ctrl.blogService.Create(userID, &req)
	if err != nil {
		response.InternalError(c)
		return
	}

	response.Success(c, http.StatusCreated, "blog created successfully", blog)
}

func (ctrl *BlogController) GetAll(c *gin.Context) {
	var params dto.BlogQueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		response.ValidationError(c, utils.FormatValidationError(err))
		return
	}

	blogs, total, err := ctrl.blogService.GetAll(&params)
	if err != nil {
		response.InternalError(c)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(params.Limit)))

	response.SuccessWithMeta(c, http.StatusOK, "blogs retrieved successfully", blogs, &response.Meta{
		Page:       params.Page,
		Limit:      params.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (ctrl *BlogController) GetByID(c *gin.Context) {
	id := c.Param("id")

	blog, err := ctrl.blogService.GetByID(id)
	if err != nil {
		if err.Error() == "blog not found" {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, http.StatusOK, "blog retrieved successfully", blog)
}

func (ctrl *BlogController) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	blog, err := ctrl.blogService.GetBySlug(slug)
	if err != nil {
		if err.Error() == "blog not found" {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, http.StatusOK, "blog retrieved successfully", blog)
}

func (ctrl *BlogController) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateBlogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, utils.FormatValidationError(err))
		return
	}

	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	blog, err := ctrl.blogService.Update(id, userID, &req)
	if err != nil {
		switch err.Error() {
		case "blog not found":
			response.NotFound(c, err.Error())
		case "forbidden: you do not own this blog":
			response.Forbidden(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}

	response.Success(c, http.StatusOK, "blog updated successfully", blog)
}

func (ctrl *BlogController) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	err := ctrl.blogService.Delete(id, userID)
	if err != nil {
		switch err.Error() {
		case "blog not found":
			response.NotFound(c, err.Error())
		case "forbidden: you do not own this blog":
			response.Forbidden(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}

	response.Success(c, http.StatusOK, "blog deleted successfully", nil)
}
