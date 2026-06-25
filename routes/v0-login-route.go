package routes

import (
	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

// UserLogin validates credentials and returns the user's owner token.
func UserLogin(c *fiber.Ctx) error {
	user := models.LoginRequest{
		Username:     c.Query("Username"),
		UserPassword: c.Query("Password"),
	}
	if user.Username == "" || user.UserPassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "Username and Password query parameters are required"})
	}

	database, err := Connection()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	defer database.CloseClientDB()

	token, err := database.Login(&user)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.Error{Error: err.Error()})
	}

	return c.JSON(models.LoginResponse{Token: token})
}
