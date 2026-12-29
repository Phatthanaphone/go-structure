package requests

// CreateProductRequest represents the request body for creating a product.
type CreateProductRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

// UpdateProductRequest represents the request body for updating a product.
type UpdateProductRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}
