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

// MockProductService is a mock implementation of ProductService
type MockProductService struct{}

func (m *MockProductService) List() ([]models.Product, error) {
	return []models.Product{{ID: 1, Name: "TestProduct"}}, nil
}

func (m *MockProductService) Get(id uint) (*models.Product, error) {
	return &models.Product{ID: id, Name: "TestProduct"}, nil
}

func (m *MockProductService) Create(req *requests.CreateProductRequest) (*models.Product, error) {
	return &models.Product{ID: 1, Name: req.Name}, nil
}

func (m *MockProductService) Update(id uint, req *requests.UpdateProductRequest) (*models.Product, error) {
	return &models.Product{ID: id, Name: req.Name}, nil
}

func (m *MockProductService) Delete(id uint) error {
	return nil
}

func setupProductTestApp() *fiber.App {
	app := fiber.New()

	service := &MockProductService{}
	controller := controllers.NewProductController(service)

	controller.RegisterRoutes(app)

	return app
}

func TestProductController_Create(t *testing.T) {
	app := setupProductTestApp()

	body, _ := json.Marshal(requests.CreateProductRequest{
		Name: "TestProduct",
	})

	req := httptest.NewRequest(http.MethodPost, "/products/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestProductController_Get(t *testing.T) {
	app := setupProductTestApp()

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestProductController_List(t *testing.T) {
	app := setupProductTestApp()

	req := httptest.NewRequest(http.MethodGet, "/products/", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestProductController_Update(t *testing.T) {
	app := setupProductTestApp()

	body, _ := json.Marshal(requests.UpdateProductRequest{
		Name: "UpdatedProduct",
	})

	req := httptest.NewRequest(http.MethodPut, "/products/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestProductController_Delete(t *testing.T) {
	app := setupProductTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
