package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	app.Post("/webhook/purchase", func(c *fiber.Ctx) error {
		fmt.Println("================================")
		fmt.Println("WEBHOOK RECEIVED AT:", time.Now())
		fmt.Println("Headers:", c.GetReqHeaders())
		fmt.Println("Body:")
		fmt.Println(string(c.Body()))
		fmt.Println("================================")

		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "webhook received",
		})
	})

	fmt.Println("Webhook server berjalan di port :4000")
	app.Listen(":4000")
}
