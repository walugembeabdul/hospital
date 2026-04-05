package authcontrollers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	userservices "github.com/walugembeabdulkareem/hospital/internal/services/userServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type DepartmentCInterface interface {
	AllDepartments(c *gin.Context)
	NewDepartment(c *gin.Context)
	SingleDepartment(c *gin.Context)
}
type DepartmentControllers struct {
	s userservices.DepartmentSInterface
}

// constructor
func NewDepartmentCConstructor(s userservices.DepartmentSInterface) DepartmentCInterface {
	return &DepartmentControllers{
		s: s,
	}
}
func (h *DepartmentControllers) AllDepartments(c *gin.Context) {
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call the service
	departments, err := h.s.GetAllDepartments(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":     "all department data",
		"departments": departments,
	})
}
func (h *DepartmentControllers) NewDepartment(c *gin.Context) {
	//get user input
	var input authdto.CreateDepartmentDto
	err := c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call service
	if err := h.s.AddNewDepartment(input, userId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "New Department added to the list",
	})
}
func (h *DepartmentControllers) SingleDepartment(c *gin.Context) {
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get url id param
	requestedId, err := credentials.GetUrlIdParam(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call the service
	department, err := h.s.GetADepartment(userId, requestedId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":    "department details",
		"department": department,
	})

}
