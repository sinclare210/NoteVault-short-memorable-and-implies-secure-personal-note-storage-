package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "SuperSecret"

func GenerateToken(email string, id uint) (string, error) {
	Token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"Email": email,
		"ID":    id,
		"exp":   time.Now().Add(time.Hour * 2).Unix(),
	})

	return Token.SignedString([]byte(secret))
}
