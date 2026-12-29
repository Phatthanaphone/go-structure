package services

import (
	"errors"

	"github.com/Phatthanaphone/go-structure/errs"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"gorm.io/gorm"
)

// UserService defines the interface for user business logic.
type UserService interface {
	List() ([]models.User, error)
	Get(id uint) (*models.User, error)
	Create(req *requests.CreateUserRequest) (*models.User, error)
	Update(id uint, req *requests.UpdateUserRequest) (*models.User, error)
	Delete(id uint) error
}

type userService struct {
	repo repositories.UserRepository
}

// NewUserService creates a new user service instance.
func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

// List retrieves all user records.
func (s *userService) List() ([]models.User, error) {
	return s.repo.FindAll()
}

// Get retrieves a user by ID.
func (s *userService) Get(id uint) (*models.User, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("User not found")
		}
		return nil, err
	}
	return entity, nil
}

// Create creates a new user.
func (s *userService) Create(req *requests.CreateUserRequest) (*models.User, error) {
	entity := &models.User{
		Name: req.Name,
	}
	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Update modifies an existing user.
func (s *userService) Update(id uint, req *requests.UpdateUserRequest) (*models.User, error) {
	entity, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrorNotFound("User not found")
		}
		return nil, err
	}
	entity.Name = req.Name
	if err := s.repo.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// Delete removes a user by ID.
func (s *userService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrorNotFound("User not found")
		}
		return err
	}
	return s.repo.Delete(id)
}
