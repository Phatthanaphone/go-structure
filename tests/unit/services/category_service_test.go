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

// MockCategoryRepository is a mock implementation of CategoryRepository
type MockCategoryRepository struct {
	Data map[uint]*models.Category
}

func NewMockCategoryRepository() *MockCategoryRepository {
	return &MockCategoryRepository{
		Data: make(map[uint]*models.Category),
	}
}

func (m *MockCategoryRepository) FindAll() ([]models.Category, error) {
	var result []models.Category
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *MockCategoryRepository) FindByID(id uint) (*models.Category, error) {
	if v, ok := m.Data[id]; ok {
		return v, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockCategoryRepository) Create(entity *models.Category) error {
	entity.ID = uint(len(m.Data) + 1)
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockCategoryRepository) Update(entity *models.Category) error {
	if _, ok := m.Data[entity.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockCategoryRepository) Delete(id uint) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify MockCategoryRepository implements repositories.CategoryRepository
var _ repositories.CategoryRepository = (*MockCategoryRepository)(nil)

func TestCategoryService_Create(t *testing.T) {
	repo := NewMockCategoryRepository()
	service := services.NewCategoryService(repo)

	req := &requests.CreateCategoryRequest{Name: "TestCategory"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "TestCategory", res.Name)
	assert.NotZero(t, res.ID)
}

func TestCategoryService_Get(t *testing.T) {
	repo := NewMockCategoryRepository()
	service := services.NewCategoryService(repo)

	// Create first
	created, _ := service.Create(&requests.CreateCategoryRequest{Name: "TestCategory"})

	// Get it
	res, err := service.Get(created.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestCategory", res.Name)
	assert.Equal(t, created.ID, res.ID)
}

func TestCategoryService_Get_NotFound(t *testing.T) {
	repo := NewMockCategoryRepository()
	service := services.NewCategoryService(repo)

	res, err := service.Get(999)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func TestCategoryService_Update(t *testing.T) {
	repo := NewMockCategoryRepository()
	service := services.NewCategoryService(repo)

	user, _ := service.Create(&requests.CreateCategoryRequest{Name: "OldCategory"})

	updateReq := &requests.UpdateCategoryRequest{Name: "NewCategory"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "NewCategory", updated.Name)
}

func TestCategoryService_Delete(t *testing.T) {
	repo := NewMockCategoryRepository()
	service := services.NewCategoryService(repo)

	user, _ := service.Create(&requests.CreateCategoryRequest{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
