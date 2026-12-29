package repositories

import (
	"github.com/Phatthanaphone/go-structure/internal/models"

	"gorm.io/gorm"
)

// ProductRepository defines the interface for product data operations.
type ProductRepository interface {
	FindAll() ([]models.Product, error)
	FindByID(id uint) (*models.Product, error)
	Create(entity *models.Product) error
	Update(entity *models.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository instance.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// FindAll retrieves all product records.
func (r *productRepository) FindAll() ([]models.Product, error) {
	var entities []models.Product
	if err := r.db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// FindByID retrieves a product by its ID.
func (r *productRepository) FindByID(id uint) (*models.Product, error) {
	var entity models.Product
	if err := r.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Create inserts a new product record.
func (r *productRepository) Create(entity *models.Product) error {
	return r.db.Create(entity).Error
}

// Update modifies an existing product record.
func (r *productRepository) Update(entity *models.Product) error {
	return r.db.Save(entity).Error
}

// Delete removes a product by its ID (soft delete).
func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}
