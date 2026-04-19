package OurServicesControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/departmentServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type ConsultationCInterface interface {
	NewConsultation(c *gin.Context)
	AllConsultations(c *gin.Context)
	ConsultationDetails(c *gin.Context)
}
type ConsultationController struct {
	s departmentServices.ConsultationSInterface
}

//constructor

func NewConsultationCConstructor(s departmentServices.ConsultationSInterface) ConsultationCInterface {
	return &ConsultationController{
		s: s,
	}
}
func (h *ConsultationController) NewConsultation(c *gin.Context) {
	//get a user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}
	//get patient visit for adding consultation from url id parameter
	requestedId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	//get user input
	var input departmentDto.CreateConsultationDto
	//bind json
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	//call service
	if err := h.s.AddNewConsultation(userId, requestedId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "consultation created successfully",
	})
}
func (h *ConsultationController) AllConsultations(c *gin.Context) {
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}
	//call service
	consultations, err := h.s.GetAllConsultations(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":       "all consultations successfully",
		"consultations": consultations,
	})
}

func (h *ConsultationController) ConsultationDetails(c *gin.Context) {
	//get userid
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}
	requestedId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	consultation, err := h.s.GetConsultationDetails(userId, requestedId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":      "consultation details successfully",
		"consultation": consultation,
	})
}
