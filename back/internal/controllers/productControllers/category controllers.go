package productControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/productDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/productServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type CategoryCInterface interface {
	NewCategory(c *gin.Context)
	AllCategories(c *gin.Context)
	CategoryDetails(c *gin.Context)
}
type CategoryController struct {
	s productServices.CategorySInterface
}

// constructor
func NewCategoryCConstructor(s productServices.CategorySInterface) CategoryCInterface {
	return &CategoryController{
		s: s,
	}
}
func (h *CategoryController) NewCategory(c *gin.Context) {
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you are not logged in",
			"Reason": err.Error(),
		})
		return
	}
	//get user input
	var input productDto.CreateProductCategoryDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "validation error",
			"Reason": err.Error(),
		})
		return
	}
	//call service
	if err := h.s.AddNewCategory(userId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "new product category added",
	})
}
func (h *CategoryController) AllCategories(c *gin.Context) {
	//get user details
	user, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you are not logged in",
			"Reason": err.Error(),
		})
		return
	}
	//call service
	categories, err := h.s.GetAllProductCategory(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":    "product category details retreived",
		"categories": categories,
	})
}
func (h *CategoryController) CategoryDetails(c *gin.Context) {
	//get userid
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get requested category
	categoryId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid requested category id",
			"reason": err.Error(),
		})
		return
	}
	//call the service
	category, err := h.s.GetCategoryDetails(userId, categoryId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "category details",
		"category": category,
	})
}
