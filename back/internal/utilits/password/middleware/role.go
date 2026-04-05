package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AllowedRoles(allowed ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		roleValue, exist := ctx.Get("role_name")
		if !exist {
			ctx.AbortWithStatusJSON(403, gin.H{
				"error": "user role doesn't exist",
			})
			return

		}
		role, ok := roleValue.(string)
		if !ok {
			ctx.AbortWithStatusJSON(403, gin.H{
				"error": "invalid user role name format",
			})
			return
		}
		//check if the use role is among those allowed
		for _, accepted := range allowed {
			if strings.EqualFold(role, accepted) {
				fmt.Printf("user role name:(%s)", role)
				ctx.Next()
				return
			}

		}
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "you lack the permission to perform this action",
			"role":  role,
		})
	}
}
