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

// MockUnitService is a mock implementation of UnitService
type MockUnitService struct{}

func (m *MockUnitService) List() ([]models.Unit, error) {
	return []models.Unit{{ID: 1, Name: "TestUnit"}}, nil
}

func (m *MockUnitService) Get(id uint) (*models.Unit, error) {
	return &models.Unit{ID: id, Name: "TestUnit"}, nil
}

func (m *MockUnitService) Create(req *requests.CreateUnitRequest) (*models.Unit, error) {
	return &models.Unit{ID: 1, Name: req.Name}, nil
}

func (m *MockUnitService) Update(id uint, req *requests.UpdateUnitRequest) (*models.Unit, error) {
	return &models.Unit{ID: id, Name: req.Name}, nil
}

func (m *MockUnitService) Delete(id uint) error {
	return nil
}

func setupUnitTestApp() *fiber.App {
	app := fiber.New()

	service := &MockUnitService{}
	controller := controllers.NewUnitController(service)

	controller.RegisterRoutes(app)

	return app
}

func TestUnitController_Create(t *testing.T) {
	app := setupUnitTestApp()

	body, _ := json.Marshal(requests.CreateUnitRequest{
		Name: "TestUnit",
	})

	req := httptest.NewRequest(http.MethodPost, "/units/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestUnitController_Get(t *testing.T) {
	app := setupUnitTestApp()

	req := httptest.NewRequest(http.MethodGet, "/units/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUnitController_List(t *testing.T) {
	app := setupUnitTestApp()

	req := httptest.NewRequest(http.MethodGet, "/units/", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUnitController_Update(t *testing.T) {
	app := setupUnitTestApp()

	body, _ := json.Marshal(requests.UpdateUnitRequest{
		Name: "UpdatedUnit",
	})

	req := httptest.NewRequest(http.MethodPut, "/units/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUnitController_Delete(t *testing.T) {
	app := setupUnitTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/units/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
