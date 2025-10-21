package app

import (
	"github.com/gofiber/fiber/v2"
)

func StartServer() {
	app := fiber.New()
	// TODO: Setup routes, middleware
	app.Listen(":8080")
}