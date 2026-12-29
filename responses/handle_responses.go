package responses

import (
	"net/http"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/gofiber/fiber/v2"
)

// ValidationError represents a single validation error (field + message).
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// APIResponse is the standard response structure for success and error.
// Success: { success: true, message, data, errors: null }
// Error:   { success: false, message, data: null, errors: [...] or null }
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Errors  interface{} `json:"errors"`
}

// NewSuccessResponse sends a 200 OK - success: true, data, errors: null.
func NewSuccessResponse(ctx *fiber.Ctx, message string, data interface{}) error {
	return ctx.Status(http.StatusOK).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

// NewCreatedResponse sends a 201 Created - success: true, data, errors: null.
func NewCreatedResponse(ctx *fiber.Ctx, message string, data interface{}) error {
	return ctx.Status(http.StatusCreated).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

// NewValidationError sends 422 - success: false, data: null, errors: [{field, message}].
func NewValidationError(ctx *fiber.Ctx, validationErrors []ValidationError) error {
	return ctx.Status(http.StatusUnprocessableEntity).JSON(APIResponse{
		Success: false,
		Message: "Validation failed",
		Data:    nil,
		Errors:  validationErrors,
	})
}

// NewErrorResponse sends general error - success: false, message, data: null, errors: null.
func NewErrorResponse(ctx *fiber.Ctx, err error) error {
	var status int
	var message string
	switch e := err.(type) {
	case errs.AppError:
		status = e.Status
		message = e.Message
	default:
		status = http.StatusInternalServerError
		message = err.Error()
	}
	return ctx.Status(status).JSON(APIResponse{
		Success: false,
		Message: message,
		Data:    nil,
		Errors:  nil,
	})
}

// NewNoContentResponse sends a 204 No Content response.
func NewNoContentResponse(ctx *fiber.Ctx) error {
	return ctx.SendStatus(http.StatusNoContent)
}
