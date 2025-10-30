package routes

import "github.com/gofiber/fiber/v2"

func Posts(r fiber.Router) {
	post := r.Group("/posts")

	post.Get("/", nil)
	post.Post("/", nil)
	post.Get("/:id", nil)
	post.Delete("/:id", nil)

}
