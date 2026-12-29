package requests

// CreateUnitRequest represents the request body for creating a unit.
type CreateUnitRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

// UpdateUnitRequest represents the request body for updating a unit.
type UpdateUnitRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}
