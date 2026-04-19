package OurServicesControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/departmentServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type PrescriptionCInterface interface {
	NewPrescription(c *gin.Context)
	AllPrescriptions(c *gin.Context)
	PrescriptionDetails(c *gin.Context)
}
type PrescriptionController struct {
	s departmentServices.PrescriptionSInterface
}

func NewPrescriptionCConstructor(s departmentServices.PrescriptionSInterface) PrescriptionCInterface {
	return &PrescriptionController{
		s: s,
	}
}
func (h *PrescriptionController) NewPrescription(c *gin.Context) {
	//get logged in user details
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	//get consultation for which a prescription is to be generated
	consultationID, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid consultation id or empty consultation id",
		})
		return
	}
	//get user input
	var input departmentDto.CreatePrescriptionDto
	err = c.BindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
		return
	}
	//call service
	if err := h.s.AddNewPrescription(userID, consultationID, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
}
func (h *PrescriptionController) AllPrescriptions(c *gin.Context) {
	userid, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}
	//call the service
	prescriptions, err := h.s.GetAllPrescriptions(userid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"prescriptions": prescriptions,
	})
}
func (h *PrescriptionController) PrescriptionDetails(c *gin.Context) {
	userid, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}
	//get url id parameter for requested prescription id
	requestedPrescription, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid prescription id or empty prescription id",
		})
		return
	}
	//call the service
	prescription, err := h.s.GetPrescriptionDetails(userid, requestedPrescription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"prescription": prescription,
	})
}
