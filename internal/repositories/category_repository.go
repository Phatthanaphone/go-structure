package repositories

import (
	"github.com/Phatthanaphone/go-structure/internal/models"

	"gorm.io/gorm"
)

// CategoryRepository defines the interface for category data operations.
type CategoryRepository interface {
	FindAll() ([]models.Category, error)
	FindByID(id uint) (*models.Category, error)
	Create(entity *models.Category) error
	Update(entity *models.Category) error
	Delete(id uint) error
}

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new category repository instance.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// FindAll retrieves all category records.
func (r *categoryRepository) FindAll() ([]models.Category, error) {
	var entities []models.Category
	if err := r.db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// FindByID retrieves a category by its ID.
func (r *categoryRepository) FindByID(id uint) (*models.Category, error) {
	var entity models.Category
	if err := r.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Create inserts a new category record.
func (r *categoryRepository) Create(entity *models.Category) error {
	return r.db.Create(entity).Error
}

// Update modifies an existing category record.
func (r *categoryRepository) Update(entity *models.Category) error {
	return r.db.Save(entity).Error
}

// Delete removes a category by its ID (soft delete).
func (r *categoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}
