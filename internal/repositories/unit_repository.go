package repositories

import (
	"github.com/Phatthanaphone/go-structure/internal/models"

	"gorm.io/gorm"
)

// UnitRepository defines the interface for unit data operations.
type UnitRepository interface {
	FindAll() ([]models.Unit, error)
	FindByID(id uint) (*models.Unit, error)
	Create(entity *models.Unit) error
	Update(entity *models.Unit) error
	Delete(id uint) error
}

type unitRepository struct {
	db *gorm.DB
}

// NewUnitRepository creates a new unit repository instance.
func NewUnitRepository(db *gorm.DB) UnitRepository {
	return &unitRepository{db: db}
}

// FindAll retrieves all unit records.
func (r *unitRepository) FindAll() ([]models.Unit, error) {
	var entities []models.Unit
	if err := r.db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// FindByID retrieves a unit by its ID.
func (r *unitRepository) FindByID(id uint) (*models.Unit, error) {
	var entity models.Unit
	if err := r.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Create inserts a new unit record.
func (r *unitRepository) Create(entity *models.Unit) error {
	return r.db.Create(entity).Error
}

// Update modifies an existing unit record.
func (r *unitRepository) Update(entity *models.Unit) error {
	return r.db.Save(entity).Error
}

// Delete removes a unit by its ID (soft delete).
func (r *unitRepository) Delete(id uint) error {
	return r.db.Delete(&models.Unit{}, id).Error
}
