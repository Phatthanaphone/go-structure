package services

import (
	"errors"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"gorm.io/gorm"
)

// UnitService defines the interface for unit business logic.
type UnitService interface {
	List() ([]models.Unit, error)
	Get(id uint) (*models.Unit, error)
	Create(req *requests.CreateUnitRequest) (*models.Unit, error)
	Update(id uint, req *requests.UpdateUnitRequest) (*models.Unit, error)
	Delete(id uint) error
}

type unitService struct {
	repo repositories.UnitRepository
}

// NewUnitService creates a new unit service instance.
func NewUnitService(repo repositories.UnitRepository) UnitService {
	return &unitService{repo: repo}
}

// List retrieves all unit records.
func (s *unitService) List() ([]models.Unit, error) {
	return s.repo.FindAll()
}

// Get retrieves a unit by ID.
func (s *unitService) Get(id uint) (*models.Unit, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Unit not found")
		}
		return nil, err
	}
	return entity, nil
}

// Create creates a new unit.
func (s *unitService) Create(req *requests.CreateUnitRequest) (*models.Unit, error) {
	entity := &models.Unit{
		Name: req.Name,
	}
	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Update modifies an existing unit.
func (s *unitService) Update(id uint, req *requests.UpdateUnitRequest) (*models.Unit, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("Unit not found")
		}
		return nil, err
	}
	entity.Name = req.Name
	if err := s.repo.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Delete removes a unit by ID.
func (s *unitService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrorNotFound("Unit not found")
		}
		return err
	}
	return s.repo.Delete(id)
}
