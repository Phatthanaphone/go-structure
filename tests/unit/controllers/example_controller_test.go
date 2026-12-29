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

// MockExampleService is a mock implementation of ExampleService
type MockExampleService struct{}

func (m *MockExampleService) List() ([]models.Example, error) {
	return []models.Example{{ID: 1, Name: "TestExample"}}, nil
}

func (m *MockExampleService) Get(id uint) (*models.Example, error) {
	return &models.Example{ID: id, Name: "TestExample"}, nil
}

func (m *MockExampleService) Create(req *requests.CreateExampleRequest) (*models.Example, error) {
	return &models.Example{ID: 1, Name: req.Name}, nil
}

func (m *MockExampleService) Update(id uint, req *requests.UpdateExampleRequest) (*models.Example, error) {
	return &models.Example{ID: id, Name: req.Name}, nil
}

func (m *MockExampleService) Delete(id uint) error {
	return nil
}

func setupExampleTestApp() *fiber.App {
	app := fiber.New()

	service := &MockExampleService{}
	controller := controllers.NewExampleController(service)

	controller.RegisterRoutes(app)

	return app
}

func TestExampleController_Create(t *testing.T) {
	app := setupExampleTestApp()

	body, _ := json.Marshal(requests.CreateExampleRequest{
		Name: "TestExample",
	})

	req := httptest.NewRequest(http.MethodPost, "/examples/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestExampleController_Get(t *testing.T) {
	app := setupExampleTestApp()

	req := httptest.NewRequest(http.MethodGet, "/examples/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestExampleController_List(t *testing.T) {
	app := setupExampleTestApp()

	req := httptest.NewRequest(http.MethodGet, "/examples/", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestExampleController_Update(t *testing.T) {
	app := setupExampleTestApp()

	body, _ := json.Marshal(requests.UpdateExampleRequest{
		Name: "UpdatedExample",
	})

	req := httptest.NewRequest(http.MethodPut, "/examples/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestExampleController_Delete(t *testing.T) {
	app := setupExampleTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/examples/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
