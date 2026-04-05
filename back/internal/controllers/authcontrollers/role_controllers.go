package authcontrollers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	userservices "github.com/walugembeabdulkareem/hospital/internal/services/userServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type RoleCInterface interface {
	MyRoles(c *gin.Context)
	SingleRole(c *gin.Context)
	NewRole(c *gin.Context)
}
type RoleController struct {
	s userservices.RoleSInterface
}

// constructor
func NewRoleCConstructor(s userservices.RoleSInterface) RoleCInterface {
	return &RoleController{
		s: s,
	}
}
func (h *RoleController) MyRoles(c *gin.Context) {
	//get user id
	UserId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//call the service
	roles, err := h.s.GetAllRoles(UserId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errorr": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "roles data retrieved",
		"roles":   roles,
	})
}
func (h *RoleController) SingleRole(c *gin.Context) {
	//get user id
	UserId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get requested role from url id parameter
	requestedID, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Error": err.Error(),
		})
		return
	}
	//call service
	role, err := h.s.GetARole(UserId, requestedID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "role details",
		"role":    role,
	})
}
func (h *RoleController) NewRole(c *gin.Context) {
	//get user id//get user id
	UserId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "kindly login",
			"Reason": err.Error(),
		})
		return
	}
	//get user input
	var input authdto.CreateRoleDto
	//bind json
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Reason": err.Error(),
			"error":  "validation errors",
		})
		return
	}
	//call service
	if err := h.s.CreateNewRole(UserId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Reason": err.Error(),
			"error":  "internal server error",
		})
		fmt.Printf("error: %v\n", err)
		return
	}
	c.JSON(200, gin.H{
		"message": "New role added ",
	})

}
