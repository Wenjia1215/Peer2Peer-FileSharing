package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	_ "github.com/gofiber/swagger"
	_ "zendx.io/P2P-Drive/docs"
	"zendx.io/P2P-Drive/setup"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "P2P-Drive API",
	})

	setup.LaunchEndpoints(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Starting P2P-Drive API on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
