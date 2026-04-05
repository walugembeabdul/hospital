package credentials

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetUrlIdParam(c *gin.Context) (uint, error) {
	idParam := c.Param("id")
	if idParam == "" {
		return 0, fmt.Errorf("id parameter is missing")
	}

	// convert string to uint64 first
	idUint64, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid id parameter: %v", err)
	}
	return uint(idUint64), nil
}
