package setup

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	swagger "github.com/gofiber/swagger"
	_ "zendx.io/P2P-Drive/docs"
	"zendx.io/P2P-Drive/routes"
)

// LaunchEndpoints registers all API endpoints.
func LaunchEndpoints(api *fiber.App) {
	api.Use(recover.New())
	api.Use(cors.New())

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api.Post("/fileAdd", routes.Add)
	api.Get("/get", routes.Get)
	api.Get("/userFiles", routes.UserFiles)
	api.Post("/userRegister", routes.UserRegister)
	api.Get("/userLogin", routes.UserLogin)
	api.Get("/peers", routes.Status)
	api.Get("/swagger/*", swagger.HandlerDefault)
}
