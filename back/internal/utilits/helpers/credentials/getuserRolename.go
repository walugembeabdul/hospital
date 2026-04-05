package credentials

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func GenerateUserRoleName(c *gin.Context) (string, error) {
	roleValue, exist := c.Get("role_name")
	if !exist {
		return "", fmt.Errorf("invalid user role,,please login")
	}
	switch v := roleValue.(type) {
	case string:
		return v, nil
	default:
		return "", fmt.Errorf("invalid user role_name type")

	}
}
