package routes

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

// UserRegister registers a new account and returns the assigned owner token.
func UserRegister(c *fiber.Ctx) error {
	var user models.RegisterRequest
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "invalid JSON request body"})
	}

	user.Email = strings.TrimSpace(user.Email)
	user.Username = strings.TrimSpace(user.Username)
	if user.Email == "" || user.UserPassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "Email and UserPassword are required"})
	}

	database, err := Connection()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	defer database.CloseClientDB()

	exists, err := database.DBemailExists(user.Email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	if exists {
		return c.Status(fiber.StatusConflict).JSON(models.Error{Error: "account with email already exists"})
	}

	if err := database.DBregister(&user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(models.RegisterResponse{Status: "registered", Token: user.Token})
}
