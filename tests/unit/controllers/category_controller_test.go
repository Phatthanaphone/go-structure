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

// MockCategoryService is a mock implementation of CategoryService
type MockCategoryService struct{}

func (m *MockCategoryService) List() ([]models.Category, error) {
	return []models.Category{{ID: 1, Name: "TestCategory"}}, nil
}

func (m *MockCategoryService) Get(id uint) (*models.Category, error) {
	return &models.Category{ID: id, Name: "TestCategory"}, nil
}

func (m *MockCategoryService) Create(req *requests.CreateCategoryRequest) (*models.Category, error) {
	return &models.Category{ID: 1, Name: req.Name}, nil
}

func (m *MockCategoryService) Update(id uint, req *requests.UpdateCategoryRequest) (*models.Category, error) {
	return &models.Category{ID: id, Name: req.Name}, nil
}

func (m *MockCategoryService) Delete(id uint) error {
	return nil
}

func setupCategoryTestApp() *fiber.App {
	app := fiber.New()

	service := &MockCategoryService{}
	controller := controllers.NewCategoryController(service)

	controller.RegisterRoutes(app)

	return app
}

func TestCategoryController_Create(t *testing.T) {
	app := setupCategoryTestApp()

	body, _ := json.Marshal(requests.CreateCategoryRequest{
		Name: "TestCategory",
	})

	req := httptest.NewRequest(http.MethodPost, "/categories/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestCategoryController_Get(t *testing.T) {
	app := setupCategoryTestApp()

	req := httptest.NewRequest(http.MethodGet, "/categories/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCategoryController_List(t *testing.T) {
	app := setupCategoryTestApp()

	req := httptest.NewRequest(http.MethodGet, "/categories/", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCategoryController_Update(t *testing.T) {
	app := setupCategoryTestApp()

	body, _ := json.Marshal(requests.UpdateCategoryRequest{
		Name: "UpdatedCategory",
	})

	req := httptest.NewRequest(http.MethodPut, "/categories/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCategoryController_Delete(t *testing.T) {
	app := setupCategoryTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/categories/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
