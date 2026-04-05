package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/walugembeabdulkareem/hospital/internal/config"
)

func GenerateToken(userId uint, role string) (string, error) {
	//get secret key
	Key := config.GetSecretKey()
	if Key == "" {
		return "", errors.New("Empty key from config file")
	}
	//set claims
	claims := jwt.MapClaims{
		"user_id":   userId,
		"role_name": role,
		"exp":       time.Now().Add(time.Minute * 30).Unix(),
	}
	tokenString := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenString.SignedString([]byte(Key))
	return token, err

}
