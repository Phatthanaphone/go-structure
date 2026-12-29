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

// MockExampleRepository is a mock implementation of ExampleRepository
type MockExampleRepository struct {
	Data map[uint]*models.Example
}

func NewMockExampleRepository() *MockExampleRepository {
	return &MockExampleRepository{
		Data: make(map[uint]*models.Example),
	}
}

func (m *MockExampleRepository) FindAll() ([]models.Example, error) {
	var result []models.Example
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *MockExampleRepository) FindByID(id uint) (*models.Example, error) {
	if v, ok := m.Data[id]; ok {
		return v, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockExampleRepository) Create(entity *models.Example) error {
	entity.ID = uint(len(m.Data) + 1)
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockExampleRepository) Update(entity *models.Example) error {
	if _, ok := m.Data[entity.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockExampleRepository) Delete(id uint) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify MockExampleRepository implements repositories.ExampleRepository
var _ repositories.ExampleRepository = (*MockExampleRepository)(nil)

func TestExampleService_Create(t *testing.T) {
	repo := NewMockExampleRepository()
	service := services.NewExampleService(repo)

	req := &requests.CreateExampleRequest{Name: "TestExample"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "TestExample", res.Name)
	assert.NotZero(t, res.ID)
}

func TestExampleService_Get(t *testing.T) {
	repo := NewMockExampleRepository()
	service := services.NewExampleService(repo)

	// Create first
	created, _ := service.Create(&requests.CreateExampleRequest{Name: "TestExample"})

	// Get it
	res, err := service.Get(created.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestExample", res.Name)
	assert.Equal(t, created.ID, res.ID)
}

func TestExampleService_Get_NotFound(t *testing.T) {
	repo := NewMockExampleRepository()
	service := services.NewExampleService(repo)

	res, err := service.Get(999)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func TestExampleService_Update(t *testing.T) {
	repo := NewMockExampleRepository()
	service := services.NewExampleService(repo)

	user, _ := service.Create(&requests.CreateExampleRequest{Name: "OldExample"})

	updateReq := &requests.UpdateExampleRequest{Name: "NewExample"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "NewExample", updated.Name)
}

func TestExampleService_Delete(t *testing.T) {
	repo := NewMockExampleRepository()
	service := services.NewExampleService(repo)

	user, _ := service.Create(&requests.CreateExampleRequest{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
