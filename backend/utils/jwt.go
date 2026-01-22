package utils

import (
	"os"
	"technical-test/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(u models.User) string {
	claims := jwt.MapClaims{"uid": u.ID, "role": u.Role, "exp": time.Now().Add(24 * time.Hour).Unix()}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := t.SignedString([]byte(os.Getenv("JWT_SECRET")))
	return s
}
