package controllers

import (
	"math"
	"technical-test/config"
	"technical-test/models"

	"github.com/gofiber/fiber/v2"
)

func ListSuppliers(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	var total int64
	config.DB.Model(&models.Supplier{}).Count(&total)

	totalPage := int(math.Ceil(float64(total) / float64(limit)))

	var suppliers []models.Supplier
	config.DB.
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&suppliers)
	return c.JSON(fiber.Map{
		"data": suppliers,
		"meta": fiber.Map{
			"page":       page,
			"limit":      limit,
			"total_data": total,
			"total_page": totalPage,
		},
	})
}
func CreateSupplier(c *fiber.Ctx) error {
	var s models.Supplier
	c.BodyParser(&s)
	config.DB.Create(&s)
	return c.JSON(fiber.Map{"message": "create success", "data": s})
}
func UpdateSupplier(c *fiber.Ctx) error {
	var s models.Supplier
	config.DB.First(&s, c.Params("id"))
	id := c.Params("id")

	var err = config.DB.First(&s, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "supplier not found",
		})
	}
	c.BodyParser(&s)
	config.DB.Save(&s)
	return c.JSON(fiber.Map{"message": "update success", "data": s})
}
func DeleteSupplier(c *fiber.Ctx) error {
	id := c.Params("id")

	var s models.Supplier

	err := config.DB.First(&s, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "supplier not found",
		})
	}
	config.DB.Delete(&s)
	return c.JSON(fiber.Map{"message": "delete success"})
}
func DetailSupplier(c *fiber.Ctx) error {
	id := c.Params("id")

	var s models.Supplier

	err := config.DB.First(&s, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "supplier not found",
		})
	}

	return c.JSON(fiber.Map{"data": s})
}
