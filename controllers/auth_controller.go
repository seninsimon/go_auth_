package controllers

import (
	"server/database"
	"server/models"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	var data map[string]string
	if err := c.BodyParser(&data); err != nil {
		return err
	}
	password, _ := bcrypt.GenerateFromPassword([]byte(data["password"]), 10)
	user := models.User{
		Name:     data["name"],
		Email:    data["email"],
		Password: password,
	}
	if err := database.DB.Create(&user).Error; err != nil {

		// Check duplicate email
		if strings.Contains(err.Error(), "duplicate key") {
			return c.Status(409).JSON(fiber.Map{
				"error": "Email already exists",
			})
		}

		// Other DB errors
		return c.Status(500).JSON(fiber.Map{
			"error": "Something went wrong",
		})
	}

	// Success
	return c.Status(201).JSON(user)

}
