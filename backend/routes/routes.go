package routes

import (
	"technical-test/controllers"
	"technical-test/middleware"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)
	app.Get("/items", controllers.ListItems)

	app.Use(middleware.Protected)
	app.Post("/logout", controllers.Logout)

	//purchase untuk user
	app.Use(middleware.Protected)
	app.Post("/purchase", controllers.CreatePurchase)
	app.Get("/supplier", controllers.ListSuppliers)
	app.Get("/purchase/:id", controllers.DetailPurchase)

	//list purchase hanya untuk admin
	app.Get("/purchases", middleware.Protected, controllers.ListPurchases)
	app.Get("/purchases/:id", middleware.Protected, controllers.DetailPurchase)

	//manajemen item & supplier hanya untuk admin
	app.Use(middleware.AdminOnly)
	app.Post("/items", controllers.CreateItem)
	app.Get("/items/:id", controllers.DetailItem)
	app.Put("/items/:id", controllers.UpdateItem)
	app.Delete("/items/:id", controllers.DeleteItem)
	app.Get("/suppliers", controllers.ListSuppliers)
	app.Get("/suppliers/:id", controllers.DetailSupplier)
	app.Post("/suppliers", controllers.CreateSupplier)
	app.Put("/suppliers/:id", controllers.UpdateSupplier)
	app.Delete("/suppliers/:id", controllers.DeleteSupplier)
}
