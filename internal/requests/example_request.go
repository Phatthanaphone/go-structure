package requests

// CreateExampleRequest represents the request body for creating a example.
type CreateExampleRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

// UpdateExampleRequest represents the request body for updating a example.
type UpdateExampleRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}
