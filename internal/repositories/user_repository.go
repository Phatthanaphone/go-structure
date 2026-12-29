package repositories

import (
	"github.com/Phatthanaphone/go-structure/internal/models"

	"gorm.io/gorm"
)

// UserRepository defines the interface for user data operations.
type UserRepository interface {
	FindAll() ([]models.User, error)
	FindByID(id uint) (*models.User, error)
	Create(entity *models.User) error
	Update(entity *models.User) error
	Delete(id uint) error
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository instance.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// FindAll retrieves all user records.
func (r *userRepository) FindAll() ([]models.User, error) {
	var entities []models.User
	if err := r.db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// FindByID retrieves a user by its ID.
func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var entity models.User
	if err := r.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Create inserts a new user record.
func (r *userRepository) Create(entity *models.User) error {
	return r.db.Create(entity).Error
}

// Update modifies an existing user record.
func (r *userRepository) Update(entity *models.User) error {
	return r.db.Save(entity).Error
}

// Delete removes a user by its ID (soft delete).
func (r *userRepository) Delete(id uint) error {
	return r.db.Delete(&models.User{}, id).Error
}
