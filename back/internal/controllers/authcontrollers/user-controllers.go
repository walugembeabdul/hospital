package authcontrollers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	userservices "github.com/walugembeabdulkareem/hospital/internal/services/userServices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type UserCInterface interface {
	RegisterUser(c *gin.Context)
	AdminRegisterUser(c *gin.Context)
	SignUpUser(c *gin.Context)
	AllUsers(c *gin.Context)
	SingleUser(c *gin.Context)
	GetUserStatus(c *gin.Context)
}
type UserController struct {
	s userservices.UserSInterface
}

// constructor
func NewUserCConstructor(s userservices.UserSInterface) UserCInterface {
	return &UserController{
		s: s,
	}
}
func (h *UserController) RegisterUser(c *gin.Context) {
	//get user input
	var input authdto.CreateUserDto
	//bind user input to json
	err := c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "validation errors",
			"Reason": err.Error(),
		})
		return
	}
	////get user role
	//createUserRole, err := credentials.GenerateUserRoleName(c)
	//if err != nil {
	//	c.JSON(http.StatusUnauthorized, gin.H{
	//		"error": err.Error(),
	//	})
	//	return
	//}
	//call the service
	if err := h.s.AddNewUser(input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "inter server error",
			"Reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "New User added",
	})

}
func (h *UserController) SignUpUser(c *gin.Context) {
	//get user input
	var input authdto.LoginUserDto
	//bind user input
	err := c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "validation error",
			"reason": err.Error(),
		})
		return
	}
	//call service
	token, user, err := h.s.LoginUser(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "login was successfully",
		"user":    user,
		"token":   token,
	})

}
func (h *UserController) AllUsers(c *gin.Context) {
	//get user input
	filter := authdto.UserFilterDto{
		Name:   c.Query("name"),
		Email:  c.Query("email"),
		Status: c.Query("status"),
	}
	//get user id
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "UnAuthorized access ..please login you account",
			"Reason": err.Error(),
		})
		return
	}
	//call the service
	users, err := h.s.GetAllUsers(userId, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"Reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "All users data",
		"users":   users,
	})

}
func (h *UserController) SingleUser(c *gin.Context) {
	///get user id
	UserId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "please confirm your logged in",
			"Reason": err.Error(),
		})
		return
	}
	//get url id parameter

	requestedID, err := credentials.GetUrlIdParam(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "you dont have access to this resource",
			"reason": err.Error(),
		})
		return
	}
	//call the service
	user, err := h.s.GetAUser(UserId, uint(requestedID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"Reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "user details",
		"user":    user,
	})

}
func (h *UserController) GetUserStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"statuses": []string{
			string(statuses.ActiveUser),
			string(statuses.SuspendedUser),
			string(statuses.TerminatedUser),
		},
	})
}
func (h *UserController) AdminRegisterUser(c *gin.Context) {
	//get signedIn user
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	//get user input
	var input authdto.CreateUserDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	//if input.Name==""{
	//	c.
	//}

	//call service
	if err := h.s.AdminRegisterNewUser(userId, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "internal server error",
			"reason": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "New User added by admin or super admin",
	})
}
