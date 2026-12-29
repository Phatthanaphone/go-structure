package routes

import "github.com/gofiber/fiber/v2"

// Routes defines the interface for route installation.
type Routes interface {
	Install(app *fiber.App)
}

// RouteRegistrar defines the interface for controllers that register routes.
type RouteRegistrar interface {
	RegisterRoutes(router fiber.Router)
}
