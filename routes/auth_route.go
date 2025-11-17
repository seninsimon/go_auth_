package routes

import (
	"server/controllers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	api := app.Group("/user")

	api.Post("/register", controllers.Register)
	api.Post("/login", controllers.Login)
	api.Post("/get-user", controllers.User)
	api.Post("/logout", controllers.Logout)
}
