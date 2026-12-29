package routes

import (
	"github.com/Phatthanaphone/go-structure/internal/controllers"
	"github.com/gofiber/fiber/v2"
)

// FiberRoutes manages route registration.
type FiberRoutes struct {
	exampleController *controllers.ExampleController
}

// NewFiberRoutes creates a new FiberRoutes instance.
func NewFiberRoutes(exampleController *controllers.ExampleController) *FiberRoutes {
	return &FiberRoutes{
		exampleController: exampleController,
	}
}

// Install registers all routes with API versioning.
func (r *FiberRoutes) Install(app *fiber.App) {
	// Health check endpoint
	app.Get("/health", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "healthy"})
	})

	// API v1 routes with versioning
	v1 := app.Group("/api/v1")

	// Register module routes
	r.exampleController.RegisterRoutes(v1)

	// TODO: Add more module routes here
	// r.userController.RegisterRoutes(v1)
}
