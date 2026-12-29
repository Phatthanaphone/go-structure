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

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	Data map[uint]*models.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		Data: make(map[uint]*models.User),
	}
}

func (m *MockUserRepository) FindAll() ([]models.User, error) {
	var result []models.User
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *MockUserRepository) FindByID(id uint) (*models.User, error) {
	if u, ok := m.Data[id]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUserRepository) Create(u *models.User) error {
	u.ID = uint(len(m.Data) + 1)
	m.Data[u.ID] = u
	return nil
}

func (m *MockUserRepository) Update(u *models.User) error {
	if _, ok := m.Data[u.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[u.ID] = u
	return nil
}

func (m *MockUserRepository) Delete(id uint) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify MockUserRepository implements repositories.UserRepository
var _ repositories.UserRepository = (*MockUserRepository)(nil)

func TestUserService_Create(t *testing.T) {
	repo := NewMockUserRepository()
	service := services.NewUserService(repo)

	req := &requests.CreateUserRequest{Name: "John"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "John", res.Name)
	assert.NotZero(t, res.ID)
}

func TestUserService_Get_NotFound(t *testing.T) {
	repo := NewMockUserRepository()
	service := services.NewUserService(repo)

	res, err := service.Get(999)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func TestUserService_Update(t *testing.T) {
	repo := NewMockUserRepository()
	service := services.NewUserService(repo)

	user, _ := service.Create(&requests.CreateUserRequest{Name: "Old"})

	updateReq := &requests.UpdateUserRequest{Name: "New"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "New", updated.Name)
}

func TestUserService_Delete(t *testing.T) {
	repo := NewMockUserRepository()
	service := services.NewUserService(repo)

	user, _ := service.Create(&requests.CreateUserRequest{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
