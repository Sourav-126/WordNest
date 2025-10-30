package routes

import (
	"socio/controllers"

	"github.com/gofiber/fiber/v2"
)

func Users(r fiber.Router) {
	users := r.Group("/users")

	users.Post("/", controllers.Add)

	users.Get("/:id", controllers.Get)
	users.Delete("/:id", controllers.Delete)

}
