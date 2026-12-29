package errs

import "net/http"

// AppError represents a standard application error with HTTP status code.
type AppError struct {
	Status  int
	Message string
	Code    string
}

func (a AppError) Error() string {
	return a.Message
}

// NewError creates a custom error with specified code and message.
func NewError(code int, errMsg string) error {
	return AppError{
		Status:  code,
		Message: errMsg,
	}
}

// ErrorBadRequest returns a 400 Bad Request error.
func ErrorBadRequest(errorMessage string) error {
	return AppError{
		Status:  http.StatusBadRequest,
		Message: errorMessage,
		Code:    "BAD_REQUEST",
	}
}

// ErrorUnauthorized returns a 401 Unauthorized error.
func ErrorUnauthorized(errorMessage string) error {
	return AppError{
		Status:  http.StatusUnauthorized,
		Message: errorMessage,
		Code:    "UNAUTHORIZED",
	}
}

// ErrorForbidden returns a 403 Forbidden error.
func ErrorForbidden(errorMessage string) error {
	return AppError{
		Status:  http.StatusForbidden,
		Message: errorMessage,
		Code:    "FORBIDDEN",
	}
}

// ErrorNotFound returns a 404 Not Found error.
func ErrorNotFound(errorMessage string) error {
	return AppError{
		Status:  http.StatusNotFound,
		Message: errorMessage,
		Code:    "NOT_FOUND",
	}
}

// ErrorConflict returns a 409 Conflict error.
func ErrorConflict(errorMessage string) error {
	return AppError{
		Status:  http.StatusConflict,
		Message: errorMessage,
		Code:    "CONFLICT",
	}
}

// ErrorUnprocessableEntity returns a 422 Unprocessable Entity error.
func ErrorUnprocessableEntity(errorMessage string) error {
	return AppError{
		Status:  http.StatusUnprocessableEntity,
		Message: errorMessage,
		Code:    "UNPROCESSABLE_ENTITY",
	}
}

// ErrorInternalServerError returns a 500 Internal Server Error.
func ErrorInternalServerError(errorMessage string) error {
	return AppError{
		Status:  http.StatusInternalServerError,
		Message: errorMessage,
		Code:    "INTERNAL_SERVER_ERROR",
	}
}
