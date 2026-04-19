package DashBoardControllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/services/Statisticservices"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/credentials"
)

type DashBoardCInterface interface {
	AllStats(c *gin.Context)
}
type DashBoardController struct {
	s Statisticservices.DashBoardSInterface
}

func NewDashBoardController(s Statisticservices.DashBoardSInterface) DashBoardCInterface {
	return &DashBoardController{
		s: s,
	}
}
func (h *DashBoardController) AllStats(c *gin.Context) {
	//get user logins
	userId, err := credentials.GenerateUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})

		return
	}
	//call the service
	stats, err := h.s.ShowAllStatistics(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}
