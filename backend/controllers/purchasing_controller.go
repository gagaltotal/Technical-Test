package controllers

import (
	"technical-test/config"
	"technical-test/models"
	"technical-test/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func CreatePurchase(c *fiber.Ctx) error {
	type Req struct {
		SupplierID uint `json:"supplier_id"`
		Items      []struct {
			ItemID uint `json:"item_id"`
			Qty    int  `json:"qty"`
		} `json:"items"`
	}

	var req Req
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid body"})
	}

	if req.SupplierID == 0 || len(req.Items) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"message": "supplier_id and items required",
		})
	}

	token := c.Locals("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)
	userID := uint(claims["uid"].(float64))

	tx := config.DB.Begin()

	purchase := models.Purchasing{
		Date:       time.Now(),
		SupplierID: req.SupplierID,
		UserID:     userID,
	}

	tx.Create(&purchase)

	total := 0.0

	for _, it := range req.Items {
		var item models.Item
		if err := tx.First(&item, it.ItemID).Error; err != nil {
			tx.Rollback()
			return c.Status(404).JSON(fiber.Map{"message": "item not found"})
		}

		if item.Stock < it.Qty {
			tx.Rollback()
			return c.Status(400).JSON(fiber.Map{"message": "stock not enough"})
		}

		sub := float64(it.Qty) * item.Price
		total += sub

		tx.Create(&models.PurchasingDetail{
			PurchasingID: purchase.ID,
			ItemID:       item.ID,
			Qty:          it.Qty,
			SubTotal:     sub,
		})

		tx.Model(&item).Update("stock", item.Stock-it.Qty)
	}

	tx.Model(&purchase).Update("grand_total", total)
	tx.Commit()

	utils.SendWebhook(purchase)

	return c.JSON(purchase)
}
func DetailPurchase(c *fiber.Ctx) error {
	id := c.Params("id")

	var purchase models.Purchasing

	err := config.DB.
		Preload("Details").
		Preload("Details.Item").
		First(&purchase, id).Error

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "purchase not found",
		})
	}

	return c.JSON(fiber.Map{"data": purchase})
}
func ListPurchases(c *fiber.Ctx) error {
	var purchases []models.Purchasing
	var page int = c.QueryInt("page", 1)
	var limit int = c.QueryInt("limit", 10)

	offset := (page - 1) * limit

	config.DB.Offset(offset).Limit(limit).
		Preload("Supplier").
		Preload("User").
		Preload("Details").
		Preload("Details.Item").
		Find(&purchases)
	return c.JSON(fiber.Map{"data": purchases})
}
