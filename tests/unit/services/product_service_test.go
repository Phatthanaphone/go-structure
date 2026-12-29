package services_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"
	"github.com/Phatthanaphone/go-structure/internal/requests"
	"github.com/Phatthanaphone/go-structure/internal/services"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// MockProductRepository is a mock implementation of ProductRepository
type MockProductRepository struct {
	Data map[uint]*models.Product
}

func NewMockProductRepository() *MockProductRepository {
	return &MockProductRepository{
		Data: make(map[uint]*models.Product),
	}
}

func (m *MockProductRepository) FindAll() ([]models.Product, error) {
	var result []models.Product
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *MockProductRepository) FindByID(id uint) (*models.Product, error) {
	if v, ok := m.Data[id]; ok {
		return v, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockProductRepository) Create(entity *models.Product) error {
	entity.ID = uint(len(m.Data) + 1)
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockProductRepository) Update(entity *models.Product) error {
	if _, ok := m.Data[entity.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockProductRepository) Delete(id uint) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify MockProductRepository implements repositories.ProductRepository
var _ repositories.ProductRepository = (*MockProductRepository)(nil)

func TestProductService_Create(t *testing.T) {
	repo := NewMockProductRepository()
	service := services.NewProductService(repo)

	req := &requests.CreateProductRequest{Name: "TestProduct"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "TestProduct", res.Name)
	assert.NotZero(t, res.ID)
}

func TestProductService_Get(t *testing.T) {
	repo := NewMockProductRepository()
	service := services.NewProductService(repo)

	// Create first
	created, _ := service.Create(&requests.CreateProductRequest{Name: "TestProduct"})

	// Get it
	res, err := service.Get(created.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestProduct", res.Name)
	assert.Equal(t, created.ID, res.ID)
}

func TestProductService_Get_NotFound(t *testing.T) {
	repo := NewMockProductRepository()
	service := services.NewProductService(repo)

	res, err := service.Get(999)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func TestProductService_Update(t *testing.T) {
	repo := NewMockProductRepository()
	service := services.NewProductService(repo)

	user, _ := service.Create(&requests.CreateProductRequest{Name: "OldProduct"})

	updateReq := &requests.UpdateProductRequest{Name: "NewProduct"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "NewProduct", updated.Name)
}

func TestProductService_Delete(t *testing.T) {
	repo := NewMockProductRepository()
	service := services.NewProductService(repo)

	user, _ := service.Create(&requests.CreateProductRequest{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
