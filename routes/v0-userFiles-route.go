package routes

import (
	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

// UserFiles returns file metadata for the provided owner token.
func UserFiles(c *fiber.Ctx) error {
	owner := c.Query("Token")
	if owner == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "Token query parameter is required"})
	}

	database, err := Connection()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	defer database.CloseClientDB()

	files, err := database.GetUserFiles(owner)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}

	return c.JSON(models.UserFileResponse{Userfiles: files})
}
