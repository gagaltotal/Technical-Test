package middleware

import (
	"os"
	"technical-test/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Protected(c *fiber.Ctx) error {
	auth := c.Get("Authorization")
	if auth == "" {
		return c.SendStatus(401)
	}

	tokenStr := auth[7:]

	if utils.IsBlacklisted(tokenStr) {
		return c.Status(401).JSON(fiber.Map{
			"message": "token revoked",
		})
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil || !token.Valid {
		return c.SendStatus(401)
	}

	c.Locals("user", token)
	return c.Next()
}
