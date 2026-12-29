package controllers

import (
	"strconv"

	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/responses"
	"github.com/Phatthanaphone/go-structure/validation"

	"github.com/gofiber/fiber/v2"
)

// CategoryController handles HTTP requests for category resources.
type CategoryController struct {
	service services.CategoryService
}

// NewCategoryController creates a new category controller instance.
func NewCategoryController(service services.CategoryService) *CategoryController {
	return &CategoryController{service: service}
}

// RegisterRoutes registers all category routes.
func (c *CategoryController) RegisterRoutes(router fiber.Router) {
	group := router.Group("/categories")
	group.Get("/", c.List)         // GET /categories
	group.Get("/:id", c.Get)       // GET /categories/:id
	group.Post("/", c.Create)      // POST /categories
	group.Put("/:id", c.Update)    // PUT /categories/:id
	group.Delete("/:id", c.Delete) // DELETE /categories/:id
}

// List retrieves all categories.
// @Summary      List all categories
// @Description  Get a list of all categories
// @Tags         categories
// @Accept       json
// @Produce      json
// @Success      200  {object}  responses.APIResponse
// @Router       /categories [get]
func (c *CategoryController) List(ctx *fiber.Ctx) error {
	data, err := c.service.List()
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Category retrieved successfully", data)
}

// Get retrieves a category by ID.
// @Summary      Get a category
// @Description  Get a category by its ID
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  responses.APIResponse
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /categories/{id} [get]
func (c *CategoryController) Get(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	data, err := c.service.Get(uint(id))
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Category retrieved successfully", data)
}

// Create creates a new category.
// @Summary      Create a category
// @Description  Create a new category
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        request  body      requests.CreateCategoryRequest  true  "Create Category Request"
// @Success      201      {object}  responses.APIResponse
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /categories [post]
func (c *CategoryController) Create(ctx *fiber.Ctx) error {
	var req requests.CreateCategoryRequest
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
	return responses.NewCreatedResponse(ctx, "Category created successfully", data)
}

// Update modifies an existing category.
// @Summary      Update a category
// @Description  Update an existing category by ID
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Category ID"
// @Param        request  body      requests.UpdateCategoryRequest  true  "Update Category Request"
// @Success      200      {object}  responses.APIResponse
// @Failure      404      {object}  responses.ProblemDetail
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /categories/{id} [put]
func (c *CategoryController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	var req requests.UpdateCategoryRequest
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
	return responses.NewSuccessResponse(ctx, "Category updated successfully", data)
}

// Delete removes a category by ID.
// @Summary      Delete a category
// @Description  Delete a category by its ID
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      204
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /categories/{id} [delete]
func (c *CategoryController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if err := c.service.Delete(uint(id)); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewNoContentResponse(ctx)
}
