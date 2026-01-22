package controllers

import (
	"technical-test/config"
	"technical-test/models"
	"technical-test/utils"

	"github.com/gofiber/fiber/v2"
)

func Register(c *fiber.Ctx) error {
	var u models.User
	c.BodyParser(&u)
	u.Password = utils.HashPassword(u.Password)
	u.Role = "user"
	config.DB.Create(&u)
	return c.JSON(u)
}
func Login(c *fiber.Ctx) error {
	var r models.User
	var u models.User
	c.BodyParser(&r)
	config.DB.Where("username=?", r.Username).First(&u)
	if !utils.CheckPassword(u.Password, r.Password) {
		return c.Status(401).JSON(fiber.Map{"message": "invalid"})
	}
	return c.JSON(fiber.Map{"token": utils.GenerateToken(u)})
}
func Logout(c *fiber.Ctx) error {
	auth := c.Get("Authorization")
	if auth == "" {
		return c.SendStatus(401)
	}

	tokenStr := auth[7:]

	utils.BlacklistToken(tokenStr)

	return c.JSON(fiber.Map{
		"message": "logout success, token revoked",
	})
}
