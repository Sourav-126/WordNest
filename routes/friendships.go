package routes

import "github.com/gofiber/fiber/v2"

func Friendships(r fiber.Router) {
	friends := r.Group("/friends")

	friends.Get("/", nil)
	friends.Post("/:id", nil)

	friends.Delete("/", nil)

}
