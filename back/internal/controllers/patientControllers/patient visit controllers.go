package patientControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/services/patientServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type PatientVisitCInterface interface {
	NewPatientVisit(c *gin.Context)
	AllVisits(c *gin.Context)
	VisitDetails(c *gin.Context)
	PatientAndVisitsInfo(c *gin.Context)
}
type PatientVisitsController struct {
	s patientServices.PatientVisitsSInterface
}

// constructor
func NewPatientVisitCConstructor(s patientServices.PatientVisitsSInterface) PatientVisitCInterface {
	return &PatientVisitsController{
		s: s,
	}
}
func (h *PatientVisitsController) NewPatientVisit(c *gin.Context) {
	//get id for user to create this
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "invalid user logins",
			"reason": err.Error(),
		})
		return
	}
	//get user input
	var input patientDto.CreatePatientVisitDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid input",
			"reason": err.Error(),
		})
		return
	}

	//call service
	if err := h.s.AddNewPatientVisit(userId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "patient visit creation failed",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "patient visit created successfully",
	})
}
func (h *PatientVisitsController) AllVisits(c *gin.Context) {
	//get logged in user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user logins",
		})
		return
	}
	//call service
	visits, err := h.s.GetAllPatientVisit(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "patient visit listing failed",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "patient visit listing successfully",
		"visits":  visits,
	})
}
func (h *PatientVisitsController) VisitDetails(c *gin.Context) {
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user logins",
		})
		return
	}
	//get requested visit id for url param
	requestedId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "invalid visit id input",
			"reason": err.Error(),
		})
		return
	}
	//call the service
	visit, err := h.s.GetPatientVisitDetails(userId, requestedId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "patient visit listing failed",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "patient visit listing successfully",
		"visit":   visit,
	})
}
func (h *PatientVisitsController) PatientAndVisitsInfo(c *gin.Context) {
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user logins",
		})
		return
	}
	patientId, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid visit id input",
		})
		return
	}
	//call the service
	patientVisitInfo, err := h.s.GetAPatientWithVisitInfo(userId, patientId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "patient visit listing failed",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   "patient visit listing successfully",
		"visitInfo": patientVisitInfo,
	})
}
