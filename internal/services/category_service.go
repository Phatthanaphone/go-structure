package services

import (
	"errors"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"gorm.io/gorm"
)

// CategoryService defines the interface for category business logic.
type CategoryService interface {
	List() ([]models.Category, error)
	Get(id uint) (*models.Category, error)
	Create(req *requests.CreateCategoryRequest) (*models.Category, error)
	Update(id uint, req *requests.UpdateCategoryRequest) (*models.Category, error)
	Delete(id uint) error
}

type categoryService struct {
	repo repositories.CategoryRepository
}

// NewCategoryService creates a new category service instance.
func NewCategoryService(repo repositories.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

// List retrieves all category records.
func (s *categoryService) List() ([]models.Category, error) {
	return s.repo.FindAll()
}

// Get retrieves a category by ID.
func (s *categoryService) Get(id uint) (*models.Category, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Category not found")
		}
		return nil, err
	}
	return entity, nil
}

// Create creates a new category.
func (s *categoryService) Create(req *requests.CreateCategoryRequest) (*models.Category, error) {
	entity := &models.Category{
		Name: req.Name,
	}
	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Update modifies an existing category.
func (s *categoryService) Update(id uint, req *requests.UpdateCategoryRequest) (*models.Category, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Category not found")
		}
		return nil, err
	}
	entity.Name = req.Name
	if err := s.repo.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Delete removes a category by ID.
func (s *categoryService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrorNotFound("Category not found")
		}
		return err
	}
	return s.repo.Delete(id)
}
