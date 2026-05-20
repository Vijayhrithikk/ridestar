package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID string, role string, secret string) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(secret))
}

// "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzkyOTQxMjAsInJvbGUiOiJyaWRlciIsInVzZXJfaWQiOiIxMDBiNzllMy1hYjdmLTQzOWYtYTAwYi1iYjY0YjY4MGYwZGEifQ.mmIOqTXNqlCsPlR3ag7OFSXeXvuOFIGCM3UEttzYQjU"
