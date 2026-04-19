package productControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/dto/productDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/productServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type ProductCInterface interface {
	NewProduct(c *gin.Context)
	AllProducts(c *gin.Context)
	ProductDetails(c *gin.Context)
	GetProductStatuses(c *gin.Context)
}
type ProductController struct {
	s productServices.ProductSInterface
}

func NewProductCConstructor(s productServices.ProductSInterface) ProductCInterface {
	return &ProductController{
		s: s,
	}
}
func (h *ProductController) NewProduct(c *gin.Context) {
	//get user id
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you are not logged in",
			"reason": err.Error(),
		})
		return
	}
	//get user input
	var input productDto.CreateProduct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid request body",
			"reason": err.Error(),
		})
		return
	}
	//call service
	if err := h.s.AddNewProduct(userID, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "product added successfully",
	})
}
func (h *ProductController) AllProducts(c *gin.Context) {
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you are not logged in",
			"reason": err.Error(),
		})
		return
	}
	//call service
	products, err := h.s.GetAllProducts(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"products": products,
	})
}
func (h *ProductController) ProductDetails(c *gin.Context) {
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you are not logged in",
			"reason": err.Error(),
		})
		return
	}
	//get id parameter from url
	requestedProductId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request product id",
		})
		return
	}
	//call service
	product, err := h.s.GetProductByID(userID, requestedProductId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"product": product,
	})
}
func (h *ProductController) GetProductStatuses(c *gin.Context) {
	c.JSON(200, gin.H{
		"statuses": []string{
			string(statuses.AvailableProduct),
			string(statuses.OutOfStockProduct),
			string(statuses.ExpiredProduct),
		},
	})
}
