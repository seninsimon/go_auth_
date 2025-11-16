package main

import (
	"server/database"
	"server/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {

	database.DBconn()
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	routes.Setup(app)
	app.Listen(":3000")
}
