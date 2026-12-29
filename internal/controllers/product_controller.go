package controllers

import (
	"strconv"

	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/responses"
	"github.com/Phatthanaphone/go-structure/validation"

	"github.com/gofiber/fiber/v2"
)

// ProductController handles HTTP requests for product resources.
type ProductController struct {
	service services.ProductService
}

// NewProductController creates a new product controller instance.
func NewProductController(service services.ProductService) *ProductController {
	return &ProductController{service: service}
}

// RegisterRoutes registers all product routes.
func (c *ProductController) RegisterRoutes(router fiber.Router) {
	group := router.Group("/products")
	group.Get("/", c.List)         // GET /products
	group.Get("/:id", c.Get)       // GET /products/:id
	group.Post("/", c.Create)      // POST /products
	group.Put("/:id", c.Update)    // PUT /products/:id
	group.Delete("/:id", c.Delete) // DELETE /products/:id
}

// List retrieves all products.
// @Summary      List all products
// @Description  Get a list of all products
// @Tags         products
// @Accept       json
// @Produce      json
// @Success      200  {object}  responses.APIResponse
// @Router       /products [get]
func (c *ProductController) List(ctx *fiber.Ctx) error {
	data, err := c.service.List()
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Product retrieved successfully", data)
}

// Get retrieves a product by ID.
// @Summary      Get a product
// @Description  Get a product by its ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  responses.APIResponse
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /products/{id} [get]
func (c *ProductController) Get(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	data, err := c.service.Get(uint(id))
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Product retrieved successfully", data)
}

// Create creates a new product.
// @Summary      Create a product
// @Description  Create a new product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        request  body      requests.CreateProductRequest  true  "Create Product Request"
// @Success      201      {object}  responses.APIResponse
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /products [post]
func (c *ProductController) Create(ctx *fiber.Ctx) error {
	var req requests.CreateProductRequest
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
	return responses.NewCreatedResponse(ctx, "Product created successfully", data)
}

// Update modifies an existing product.
// @Summary      Update a product
// @Description  Update an existing product by ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Product ID"
// @Param        request  body      requests.UpdateProductRequest  true  "Update Product Request"
// @Success      200      {object}  responses.APIResponse
// @Failure      404      {object}  responses.ProblemDetail
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /products/{id} [put]
func (c *ProductController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	var req requests.UpdateProductRequest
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
	return responses.NewSuccessResponse(ctx, "Product updated successfully", data)
}

// Delete removes a product by ID.
// @Summary      Delete a product
// @Description  Delete a product by its ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      204
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /products/{id} [delete]
func (c *ProductController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if err := c.service.Delete(uint(id)); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewNoContentResponse(ctx)
}
