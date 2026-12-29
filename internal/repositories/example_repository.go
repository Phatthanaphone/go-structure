package repositories

import (
	"github.com/Phatthanaphone/go-structure/internal/models"

	"gorm.io/gorm"
)

// ExampleRepository defines the interface for example data operations.
type ExampleRepository interface {
	FindAll() ([]models.Example, error)
	FindByID(id uint) (*models.Example, error)
	Create(entity *models.Example) error
	Update(entity *models.Example) error
	Delete(id uint) error
}

type exampleRepository struct {
	db *gorm.DB
}

// NewExampleRepository creates a new example repository instance.
func NewExampleRepository(db *gorm.DB) ExampleRepository {
	return &exampleRepository{db: db}
}

// FindAll retrieves all example records.
func (r *exampleRepository) FindAll() ([]models.Example, error) {
	var entities []models.Example
	if err := r.db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// FindByID retrieves a example by its ID.
func (r *exampleRepository) FindByID(id uint) (*models.Example, error) {
	var entity models.Example
	if err := r.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Create inserts a new example record.
func (r *exampleRepository) Create(entity *models.Example) error {
	return r.db.Create(entity).Error
}

// Update modifies an existing example record.
func (r *exampleRepository) Update(entity *models.Example) error {
	return r.db.Save(entity).Error
}

// Delete removes a example by its ID (soft delete).
func (r *exampleRepository) Delete(id uint) error {
	return r.db.Delete(&models.Example{}, id).Error
}
