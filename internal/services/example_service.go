package services

import (
	"errors"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"gorm.io/gorm"
)

// ExampleService defines the interface for example business logic.
type ExampleService interface {
	List() ([]models.Example, error)
	Get(id uint) (*models.Example, error)
	Create(req *requests.CreateExampleRequest) (*models.Example, error)
	Update(id uint, req *requests.UpdateExampleRequest) (*models.Example, error)
	Delete(id uint) error
}

type exampleService struct {
	repo repositories.ExampleRepository
}

// NewExampleService creates a new example service instance.
func NewExampleService(repo repositories.ExampleRepository) ExampleService {
	return &exampleService{repo: repo}
}

// List retrieves all example records.
func (s *exampleService) List() ([]models.Example, error) {
	return s.repo.FindAll()
}

// Get retrieves a example by ID.
func (s *exampleService) Get(id uint) (*models.Example, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Example not found")
		}
		return nil, err
	}
	return entity, nil
}

// Create creates a new example.
func (s *exampleService) Create(req *requests.CreateExampleRequest) (*models.Example, error) {
	entity := &models.Example{
		Name: req.Name,
	}
	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Update modifies an existing example.
func (s *exampleService) Update(id uint, req *requests.UpdateExampleRequest) (*models.Example, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Example not found")
		}
		return nil, err
	}
	entity.Name = req.Name
	if err := s.repo.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Delete removes a example by ID.
func (s *exampleService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrorNotFound("Example not found")
		}
		return err
	}
	return s.repo.Delete(id)
}
