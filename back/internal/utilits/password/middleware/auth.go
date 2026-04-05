package middleware

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/walugembeabdulkareem/hospital/internal/config"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//get my secret key
		Key := config.GetSecretKey()
		if Key == "" {
			ctx.AbortWithStatusJSON(500, gin.H{
				"error": "empty or invalid key from config file in the auth middleware",
			})
			return
		}

		//allow cors for frontend
		if ctx.Request.Method == "OPTIONS" {
			ctx.Next()
			return

		}

		//declare header
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.AbortWithStatusJSON(500, gin.H{
				"error": "invalid Authorization header",
			})
			return

		}

		//check header format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.AbortWithStatusJSON(401, gin.H{
				"error": "invalid headers in auth middleware",
			})
			return

		}
		tokenString := parts[1]

		//parse token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			//check signing method
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("invalid token signin method in middleware")
			}
			return []byte(Key), nil

		})
		if err != nil || !token.Valid {
			ctx.AbortWithStatusJSON(401, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		//extract role and id
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.AbortWithStatusJSON(401, gin.H{
				"error": "invalid token claims",
			})
			return
		}
		userid, ok := claims["user_id"].(float64)
		if !ok {
			ctx.AbortWithStatusJSON(401, gin.H{
				"error": "invalid user id format",
			})
			return
		}
		roleName, ok := claims["role_name"].(string)
		if !ok {
			ctx.AbortWithStatusJSON(403, gin.H{
				"error": "invalid user role name format",
			})
			return
		}
		userIdUint := uint(userid)
		fmt.Printf("user id (%v) and user role name (%s) from middleware ", userIdUint, roleName)
		ctx.Set("user_id", userIdUint)
		ctx.Set("role_name", roleName)
		ctx.Next()
	}
}
