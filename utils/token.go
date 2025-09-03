package utils

import (
	"errors"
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

func VerifyToken(token string) (string, uint, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", 0, err
	}

	isValid := parsedToken.Valid
	if !isValid {
		return "", 0, errors.New("invalid token parse")
	}

	Claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return "", 0, errors.New("invalid claims")
	}

	Email := Claims["Email"].(string)
	ID := uint(Claims["ID"].(float64))

	return Email, ID, nil

}
