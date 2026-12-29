package controllers

import (
	"strconv"

	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/responses"
	"github.com/Phatthanaphone/go-structure/validation"

	"github.com/gofiber/fiber/v2"
)

// UserController handles HTTP requests for user resources.
type UserController struct {
	service services.UserService
}

// NewUserController creates a new user controller instance.
func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}

// RegisterRoutes registers all user routes.
func (c *UserController) RegisterRoutes(router fiber.Router) {
	group := router.Group("/users")
	group.Get("/", c.List)         // GET /users
	group.Get("/:id", c.Get)       // GET /users/:id
	group.Post("/", c.Create)      // POST /users
	group.Put("/:id", c.Update)    // PUT /users/:id
	group.Delete("/:id", c.Delete) // DELETE /users/:id
}

// List retrieves all users.
// @Summary      List all users
// @Description  Get a list of all users
// @Tags         users
// @Accept       json
// @Produce      json
// @Success      200  {object}  responses.APIResponse
// @Router       /users [get]
func (c *UserController) List(ctx *fiber.Ctx) error {
	data, err := c.service.List()
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "User retrieved successfully", data)
}

// Get retrieves a user by ID.
// @Summary      Get a user
// @Description  Get a user by its ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  responses.APIResponse
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /users/{id} [get]
func (c *UserController) Get(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	data, err := c.service.Get(uint(id))
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "User retrieved successfully", data)
}

// Create creates a new user.
// @Summary      Create a user
// @Description  Create a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      requests.CreateUserRequest  true  "Create User Request"
// @Success      201      {object}  responses.APIResponse
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /users [post]
func (c *UserController) Create(ctx *fiber.Ctx) error {
	var req requests.CreateUserRequest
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
	return responses.NewCreatedResponse(ctx, "User created successfully", data)
}

// Update modifies an existing user.
// @Summary      Update a user
// @Description  Update an existing user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "User ID"
// @Param        request  body      requests.UpdateUserRequest  true  "Update User Request"
// @Success      200      {object}  responses.APIResponse
// @Failure      404      {object}  responses.ProblemDetail
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /users/{id} [put]
func (c *UserController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	var req requests.UpdateUserRequest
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
	return responses.NewSuccessResponse(ctx, "User updated successfully", data)
}

// Delete removes a user by ID.
// @Summary      Delete a user
// @Description  Delete a user by its ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      204
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /users/{id} [delete]
func (c *UserController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if err := c.service.Delete(uint(id)); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewNoContentResponse(ctx)
}
