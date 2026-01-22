package main

import (
	"fmt"
	"technical-test/config"
	"technical-test/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	app := fiber.New()

	//handle CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Authorization, Content-Type",
	}))

	config.LoadEnv()
	config.ConnectDB()
	routes.Setup(app)
	fmt.Println("server berjalan di port : 3000")
	app.Listen(":3000")
}
