package labControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/labDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/labServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type LabRequestCInterface interface {
	NewLabRequest(c *gin.Context)
	AllLabRequests(c *gin.Context)
	LabRequestDetails(c *gin.Context)
}
type LabRequestController struct {
	s labServices.LabRequestSInterface
}

func NewLabRequesCConstructor(s labServices.LabRequestSInterface) LabRequestCInterface {
	return &LabRequestController{
		s: s,
	}
}
func (h *LabRequestController) NewLabRequest(c *gin.Context) {
	///get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	///get consultation id from url parameter

	requestedId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	}
	//get user input
	var input labDto.CreateLabRequestDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	}
	//call service
	if err := h.s.AddNewLabRequest(userId, requestedId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Lab Request Created Successfully",
	})

}
func (h *LabRequestController) AllLabRequests(c *gin.Context) {
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	//call the service
	requests, err := h.s.GetAllLabRequests(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "Lab Request List",
		"requests": requests,
	})
}
func (h *LabRequestController) LabRequestDetails(c *gin.Context) {
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	//get request from  url param
	requetedId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	//call service
	request, err := h.s.GetLabRequestDetails(userId, requetedId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Lab Request Details",
		"request": request,
	})
}
