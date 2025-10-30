package server

import (
	"socio/routes"

	"github.com/gofiber/fiber/v2"
)

//Default Error Handler

func errHandler(c *fiber.Ctx, e error) error {
	msg := e.Error()
	return c.Status(fiber.StatusInternalServerError).JSON(msg)
}

// Not Found Handler
var notFoundHandler = func(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotFound).JSON("Requested Resource not Found")
}

func AddRoutes(app *fiber.App) {
	baseRouter := app.Group("/socio")

	routes.Users(baseRouter)
	routes.Friendships(baseRouter)
	// routes.Posts(postRouter)
}
