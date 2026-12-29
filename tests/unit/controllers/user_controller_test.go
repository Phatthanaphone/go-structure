package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/controllers"
	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/requests"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// MockUserService is a mock implementation of UserService
type MockUserService struct{}

func (m *MockUserService) List() ([]models.User, error) {
	return []models.User{{ID: 1, Name: "John"}}, nil
}

func (m *MockUserService) Get(id uint) (*models.User, error) {
	return &models.User{ID: id, Name: "John"}, nil
}

func (m *MockUserService) Create(req *requests.CreateUserRequest) (*models.User, error) {
	return &models.User{ID: 1, Name: req.Name}, nil
}

func (m *MockUserService) Update(id uint, req *requests.UpdateUserRequest) (*models.User, error) {
	return &models.User{ID: id, Name: req.Name}, nil
}

func (m *MockUserService) Delete(id uint) error {
	return nil
}

func setupTestApp() *fiber.App {
	app := fiber.New()

	service := &MockUserService{}
	controller := controllers.NewUserController(service)

	controller.RegisterRoutes(app)

	return app
}

func TestUserController_Create(t *testing.T) {
	app := setupTestApp()

	body, _ := json.Marshal(requests.CreateUserRequest{
		Name: "John",
	})

	req := httptest.NewRequest(http.MethodPost, "/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestUserController_Get(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUserController_Delete(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
