package controllers

import (
	"strconv"

	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/responses"
	"github.com/Phatthanaphone/go-structure/validation"

	"github.com/gofiber/fiber/v2"
)

// ExampleController handles HTTP requests for example resources.
type ExampleController struct {
	service services.ExampleService
}

// NewExampleController creates a new example controller instance.
func NewExampleController(service services.ExampleService) *ExampleController {
	return &ExampleController{service: service}
}

// RegisterRoutes registers all example routes.
func (c *ExampleController) RegisterRoutes(router fiber.Router) {
	group := router.Group("/examples")
	group.Get("/", c.List)         // GET /examples
	group.Get("/:id", c.Get)       // GET /examples/:id
	group.Post("/", c.Create)      // POST /examples
	group.Put("/:id", c.Update)    // PUT /examples/:id
	group.Delete("/:id", c.Delete) // DELETE /examples/:id
}

// List retrieves all examples.
// @Summary      List all examples
// @Description  Get a list of all examples
// @Tags         examples
// @Accept       json
// @Produce      json
// @Success      200  {object}  responses.APIResponse
// @Router       /examples [get]
func (c *ExampleController) List(ctx *fiber.Ctx) error {
	data, err := c.service.List()
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Example retrieved successfully", data)
}

// Get retrieves a example by ID.
// @Summary      Get a example
// @Description  Get a example by its ID
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Example ID"
// @Success      200  {object}  responses.APIResponse
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /examples/{id} [get]
func (c *ExampleController) Get(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	data, err := c.service.Get(uint(id))
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Example retrieved successfully", data)
}

// Create creates a new example.
// @Summary      Create a example
// @Description  Create a new example
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        request  body      requests.CreateExampleRequest  true  "Create Example Request"
// @Success      201      {object}  responses.APIResponse
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /examples [post]
func (c *ExampleController) Create(ctx *fiber.Ctx) error {
	var req requests.CreateExampleRequest
	if err := ctx.BodyParser(&req); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if errMsg, err := validation.ValidateStruct(req); err != nil {
		return responses.NewValidationError(ctx, []responses.ValidationError{{Field: "validation", Message: errMsg}})
	}
	data, err := c.service.Create(&req)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewCreatedResponse(ctx, "Example created successfully", data)
}

// Update modifies an existing example.
// @Summary      Update a example
// @Description  Update an existing example by ID
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Example ID"
// @Param        request  body      requests.UpdateExampleRequest  true  "Update Example Request"
// @Success      200      {object}  responses.APIResponse
// @Failure      404      {object}  responses.ProblemDetail
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /examples/{id} [put]
func (c *ExampleController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	var req requests.UpdateExampleRequest
	if err := ctx.BodyParser(&req); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if errMsg, err := validation.ValidateStruct(req); err != nil {
		return responses.NewValidationError(ctx, []responses.ValidationError{{Field: "validation", Message: errMsg}})
	}
	data, err := c.service.Update(uint(id), &req)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Example updated successfully", data)
}

// Delete removes a example by ID.
// @Summary      Delete a example
// @Description  Delete a example by its ID
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Example ID"
// @Success      204
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /examples/{id} [delete]
func (c *ExampleController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if err := c.service.Delete(uint(id)); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewNoContentResponse(ctx)
}
