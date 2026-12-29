package services

import (
	"errors"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"gorm.io/gorm"
)

// ProductService defines the interface for product business logic.
type ProductService interface {
	List() ([]models.Product, error)
	Get(id uint) (*models.Product, error)
	Create(req *requests.CreateProductRequest) (*models.Product, error)
	Update(id uint, req *requests.UpdateProductRequest) (*models.Product, error)
	Delete(id uint) error
}

type productService struct {
	repo repositories.ProductRepository
}

// NewProductService creates a new product service instance.
func NewProductService(repo repositories.ProductRepository) ProductService {
	return &productService{repo: repo}
}

// List retrieves all product records.
func (s *productService) List() ([]models.Product, error) {
	return s.repo.FindAll()
}

// Get retrieves a product by ID.
func (s *productService) Get(id uint) (*models.Product, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Product not found")
		}
		return nil, err
	}
	return entity, nil
}

// Create creates a new product.
func (s *productService) Create(req *requests.CreateProductRequest) (*models.Product, error) {
	entity := &models.Product{
		Name: req.Name,
	}
	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Update modifies an existing product.
func (s *productService) Update(id uint, req *requests.UpdateProductRequest) (*models.Product, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Product not found")
		}
		return nil, err
	}
	entity.Name = req.Name
	if err := s.repo.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Delete removes a product by ID.
func (s *productService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrorNotFound("Product not found")
		}
		return err
	}
	return s.repo.Delete(id)
}
