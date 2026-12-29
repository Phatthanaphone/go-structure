package controllers

import (
	"strconv"

	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"
	"github.com/Phatthanaphone/go-structure/responses"
	"github.com/Phatthanaphone/go-structure/validation"

	"github.com/gofiber/fiber/v2"
)

// UnitController handles HTTP requests for unit resources.
type UnitController struct {
	service services.UnitService
}

// NewUnitController creates a new unit controller instance.
func NewUnitController(service services.UnitService) *UnitController {
	return &UnitController{service: service}
}

// RegisterRoutes registers all unit routes.
func (c *UnitController) RegisterRoutes(router fiber.Router) {
	group := router.Group("/units")
	group.Get("/", c.List)         // GET /units
	group.Get("/:id", c.Get)       // GET /units/:id
	group.Post("/", c.Create)      // POST /units
	group.Put("/:id", c.Update)    // PUT /units/:id
	group.Delete("/:id", c.Delete) // DELETE /units/:id
}

// List retrieves all units.
// @Summary      List all units
// @Description  Get a list of all units
// @Tags         units
// @Accept       json
// @Produce      json
// @Success      200  {object}  responses.APIResponse
// @Router       /units [get]
func (c *UnitController) List(ctx *fiber.Ctx) error {
	data, err := c.service.List()
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Unit retrieved successfully", data)
}

// Get retrieves a unit by ID.
// @Summary      Get a unit
// @Description  Get a unit by its ID
// @Tags         units
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Unit ID"
// @Success      200  {object}  responses.APIResponse
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /units/{id} [get]
func (c *UnitController) Get(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	data, err := c.service.Get(uint(id))
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewSuccessResponse(ctx, "Unit retrieved successfully", data)
}

// Create creates a new unit.
// @Summary      Create a unit
// @Description  Create a new unit
// @Tags         units
// @Accept       json
// @Produce      json
// @Param        request  body      requests.CreateUnitRequest  true  "Create Unit Request"
// @Success      201      {object}  responses.APIResponse
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /units [post]
func (c *UnitController) Create(ctx *fiber.Ctx) error {
	var req requests.CreateUnitRequest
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
	return responses.NewCreatedResponse(ctx, "Unit created successfully", data)
}

// Update modifies an existing unit.
// @Summary      Update a unit
// @Description  Update an existing unit by ID
// @Tags         units
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Unit ID"
// @Param        request  body      requests.UpdateUnitRequest  true  "Update Unit Request"
// @Success      200      {object}  responses.APIResponse
// @Failure      404      {object}  responses.ProblemDetail
// @Failure      422      {object}  responses.ProblemDetail
// @Router       /units/{id} [put]
func (c *UnitController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	var req requests.UpdateUnitRequest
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
	return responses.NewSuccessResponse(ctx, "Unit updated successfully", data)
}

// Delete removes a unit by ID.
// @Summary      Delete a unit
// @Description  Delete a unit by its ID
// @Tags         units
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Unit ID"
// @Success      204
// @Failure      404  {object}  responses.ProblemDetail
// @Router       /units/{id} [delete]
func (c *UnitController) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	if err := c.service.Delete(uint(id)); err != nil {
		return responses.NewErrorResponse(ctx, err)
	}
	return responses.NewNoContentResponse(ctx)
}
