package util

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenClaims struct {
	UserID string
	Role   string
}

func GenerateToken(email string, userID string, role string, secretKey string) (string, error) {
	claims := jwt.MapClaims{
		"email":  email,
		"userID": userID,
		"role":   role,
		"exp":    time.Now().Add(time.Hour * 2).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func ValidateToken(tokenStr string, secretKey string) (*TokenClaims, error) {
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

	parsedToken, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("Unexpexted signing method")
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, errors.New("Could not parse token")
	}

	if !parsedToken.Valid {
		return nil, errors.New("Invalid token")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("Invalid token claims")
	}

	userID, ok := claims["userID"].(string)
	if !ok {
		return nil, errors.New("Invalid token claims")
	}

	role, ok := claims["role"].(string)
	if !ok {
		return nil, errors.New("Invalid token claims")
	}

	return &TokenClaims{
		UserID: userID,
		Role:   role,
	}, nil
}
