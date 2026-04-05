package credentials

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func GenerateUserId(c *gin.Context) (uint, error) {
	id, exist := c.Get("user_id")
	if !exist {
		return 0, fmt.Errorf("unauthorized,please login ")
	}
	//convert it float 64
	switch v := id.(type) {
	case float64:
		return uint(v), nil
	case int64:
		return uint(v), nil
	case uint:
		return v, nil
	default:
		return 0, fmt.Errorf("invalid user id type")
	}

}
