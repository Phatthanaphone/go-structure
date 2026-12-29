package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/Phatthanaphone/go-structure/config"
	"github.com/Phatthanaphone/go-structure/database"
	"github.com/Phatthanaphone/go-structure/internal/controllers"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/migrations"
	"github.com/Phatthanaphone/go-structure/routes"
)

func main() {
	// Connect to database
	db, err := database.PostgresConnection()
	if err != nil {
		log.Fatal(err)
	}

	// Run migrations
	if err := migrations.MigrateAll(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// Initialize example module
	exampleRepo := repositories.NewExampleRepository(db)
	exampleService := services.NewExampleService(exampleRepo)
	exampleController := controllers.NewExampleController(exampleService)

	// TODO: Add more modules here...

	// Create Fiber app with custom error handler
	app := fiber.New(fiber.Config{
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			code := http.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return ctx.Status(code).JSON(fiber.Map{
				"type":   "about:blank",
				"title":  http.StatusText(code),
				"status": code,
				"detail": err.Error(),
			})
		},
	})

	// Middleware - ECS-formatted JSON logs for Elastic/Kibana
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(func(c *fiber.Ctx) error {
		if id := c.Locals("requestid"); id != nil {
			c.SetUserContext(context.WithValue(c.Context(), "requestid", id))
		}
		return c.Next()
	})
	serviceName := config.GetEnv("app.name", "go-structure")
	app.Use(logger.New(logger.Config{
		Format:     "{\"@timestamp\":\"${time}\",\"log.level\":\"info\",\"message\":\"http request\",\"http.request.method\":\"${method}\",\"http.response.status_code\":${status},\"event.duration\":\"${latency}\",\"client.ip\":\"${ip}\",\"url.path\":\"${path}\",\"trace.id\":\"${locals:requestid}\",\"service.name\":\"" + serviceName + "\"}",
		TimeFormat: "2006-01-02T15:04:05.000Z07:00",
		TimeZone:   "UTC",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Register routes
	routes.NewFiberRoutes(exampleController).Install(app)

	// Start server
	port := config.Env("app.port")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(fmt.Sprintf(":%s", port)))
}
