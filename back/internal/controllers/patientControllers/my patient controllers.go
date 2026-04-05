package patientControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/patientServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type PatientCInterface interface {
	CreateNewPatient(c *gin.Context)
	AllPatients(c *gin.Context)
	SinglePatient(c *gin.Context)
	GetPatientStatuses(c *gin.Context)
}
type PatientController struct {
	s patientServices.PatientSInterface
}

func NewPatientCConstructor(s patientServices.PatientSInterface) PatientCInterface {
	return &PatientController{
		s: s,
	}
}
func (h *PatientController) CreateNewPatient(c *gin.Context) {
	//get a user logged in
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSONP(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get user input
	var input patientDto.CreatePatientDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSONP(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call service
	if err := h.s.AddNewPatient(userID, input); err != nil {
		c.JSONP(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": "New Patient registered successfully",
	})

}
func (h *PatientController) AllPatients(c *gin.Context) {
	//get user id
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSONP(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call service
	patients, err := h.s.GetAllPatients(userID)
	if err != nil {
		c.JSONP(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"messages": "patients retrieved successfully",
		"patients": patients,
	})

}
func (h *PatientController) SinglePatient(c *gin.Context) {
	//get user id
	userID, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSONP(http.StatusUnauthorized, gin.H{
			"reason": "invalid user id",
			"error":  err.Error(),
		})
		return
	}
	//get requested patient id
	patientId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call service
	patient, err := h.s.GetAPatient(userID, patientId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"messages": "patient retrieved successfully",
		"patient":  patient,
	})
}
func (h *PatientController) GetPatientStatuses(c *gin.Context) {

	c.JSON(200, gin.H{
		"statuses": []string{
			string(statuses.OrdinaryPatient),
			string(statuses.StaffPatient),
			string(statuses.VipPatient),
		},
	})
}
