package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AdminOnly(c *fiber.Ctx) error {
	token := c.Locals("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)
	if claims["role"] != "admin" {
		return c.Status(403).JSON(fiber.Map{"message": "admin only"})
	}
	return c.Next()
}
