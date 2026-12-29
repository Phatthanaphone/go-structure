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

// MockUnitRepository is a mock implementation of UnitRepository
type MockUnitRepository struct {
	Data map[uint]*models.Unit
}

func NewMockUnitRepository() *MockUnitRepository {
	return &MockUnitRepository{
		Data: make(map[uint]*models.Unit),
	}
}

func (m *MockUnitRepository) FindAll() ([]models.Unit, error) {
	var result []models.Unit
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *MockUnitRepository) FindByID(id uint) (*models.Unit, error) {
	if v, ok := m.Data[id]; ok {
		return v, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUnitRepository) Create(entity *models.Unit) error {
	entity.ID = uint(len(m.Data) + 1)
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockUnitRepository) Update(entity *models.Unit) error {
	if _, ok := m.Data[entity.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[entity.ID] = entity
	return nil
}

func (m *MockUnitRepository) Delete(id uint) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify MockUnitRepository implements repositories.UnitRepository
var _ repositories.UnitRepository = (*MockUnitRepository)(nil)

func TestUnitService_Create(t *testing.T) {
	repo := NewMockUnitRepository()
	service := services.NewUnitService(repo)

	req := &requests.CreateUnitRequest{Name: "TestUnit"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "TestUnit", res.Name)
	assert.NotZero(t, res.ID)
}

func TestUnitService_Get(t *testing.T) {
	repo := NewMockUnitRepository()
	service := services.NewUnitService(repo)

	// Create first
	created, _ := service.Create(&requests.CreateUnitRequest{Name: "TestUnit"})

	// Get it
	res, err := service.Get(created.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestUnit", res.Name)
	assert.Equal(t, created.ID, res.ID)
}

func TestUnitService_Get_NotFound(t *testing.T) {
	repo := NewMockUnitRepository()
	service := services.NewUnitService(repo)

	res, err := service.Get(999)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func TestUnitService_Update(t *testing.T) {
	repo := NewMockUnitRepository()
	service := services.NewUnitService(repo)

	user, _ := service.Create(&requests.CreateUnitRequest{Name: "OldUnit"})

	updateReq := &requests.UpdateUnitRequest{Name: "NewUnit"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "NewUnit", updated.Name)
}

func TestUnitService_Delete(t *testing.T) {
	repo := NewMockUnitRepository()
	service := services.NewUnitService(repo)

	user, _ := service.Create(&requests.CreateUnitRequest{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
