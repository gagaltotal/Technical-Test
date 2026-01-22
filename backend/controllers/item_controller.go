package controllers

import (
	"math"
	"technical-test/config"
	"technical-test/models"

	"github.com/gofiber/fiber/v2"
)

func ListItems(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	var total int64
	config.DB.Model(&models.Item{}).Count(&total)

	totalPage := int(math.Ceil(float64(total) / float64(limit)))

	var items []models.Item
	config.DB.
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&items)

	return c.JSON(fiber.Map{
		"data": items,
		"meta": fiber.Map{
			"page":       page,
			"limit":      limit,
			"total_data": total,
			"total_page": totalPage,
		},
	})
}

func CreateItem(c *fiber.Ctx) error {
	var i models.Item
	c.BodyParser(&i)
	config.DB.Create(&i)
	return c.JSON(fiber.Map{"message": "create success", "data": i})
}

func UpdateItem(c *fiber.Ctx) error {
	var i models.Item
	config.DB.First(&i, c.Params("id"))
	id := c.Params("id")

	var err = config.DB.First(&i, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "item not found",
		})
	}
	c.BodyParser(&i)
	config.DB.Save(&i)
	return c.JSON(fiber.Map{"message": "update success", "data": i})
}

func DeleteItem(c *fiber.Ctx) error {
	id := c.Params("id")

	var i models.Item

	err := config.DB.First(&i, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "item not found",
		})
	}

	config.DB.Delete(&i)
	return c.JSON(fiber.Map{"message": "delete success"})
}

func DetailItem(c *fiber.Ctx) error {
	id := c.Params("id")

	var i models.Item

	err := config.DB.First(&i, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "item not found",
		})
	}

	return c.JSON(fiber.Map{"data": i})
}
