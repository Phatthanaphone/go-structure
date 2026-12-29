package internal

const controllerTestTemplate = `package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"{{.ModuleName}}/internal/controllers"
	"{{.ModuleName}}/internal/models"
	"{{.ModuleName}}/internal/requests"

	"github.com/gofiber/fiber/v2"
	{{if .UsesUUID}}"github.com/google/uuid"
	{{end}}
	"github.com/stretchr/testify/assert"
)

// Mock{{.ModuleCapital}}Service is a mock implementation of {{.ModuleCapital}}Service
type Mock{{.ModuleCapital}}Service struct{}

func (m *Mock{{.ModuleCapital}}Service) List() ([]models.{{.ModuleCapital}}, error) {
	return []models.{{.ModuleCapital}}{  {ID: {{.NewID}}, Name: "Test{{.ModuleCapital}}"}  }, nil
}

func (m *Mock{{.ModuleCapital}}Service) Get(id {{.IDType}}) (*models.{{.ModuleCapital}}, error) {
	return &models.{{.ModuleCapital}}{ID: id, Name: "Test{{.ModuleCapital}}"}, nil
}

func (m *Mock{{.ModuleCapital}}Service) Create(req *requests.{{.CreateRequest}}) (*models.{{.ModuleCapital}}, error) {
	return &models.{{.ModuleCapital}}{ID: {{.NewID}}, Name: req.Name}, nil
}

func (m *Mock{{.ModuleCapital}}Service) Update(id {{.IDType}}, req *requests.{{.UpdateRequest}}) (*models.{{.ModuleCapital}}, error) {
	return &models.{{.ModuleCapital}}{ID: id, Name: req.Name}, nil
}

func (m *Mock{{.ModuleCapital}}Service) Delete(id {{.IDType}}) error {
	return nil
}

func setup{{.ModuleCapital}}TestApp() *fiber.App {
	app := fiber.New()

	service := &Mock{{.ModuleCapital}}Service{}
	controller := controllers.New{{.ModuleCapital}}Controller(service)

	controller.RegisterRoutes(app)

	return app
}

func Test{{.ModuleCapital}}Controller_Create(t *testing.T) {
	app := setup{{.ModuleCapital}}TestApp()

	body, _ := json.Marshal(requests.{{.CreateRequest}}{
		Name: "Test{{.ModuleCapital}}",
	})

	req := httptest.NewRequest(http.MethodPost, "/{{.ModulePlural}}/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func Test{{.ModuleCapital}}Controller_Get(t *testing.T) {
	app := setup{{.ModuleCapital}}TestApp()

	req := httptest.NewRequest(http.MethodGet, "/{{.ModulePlural}}/"+{{.RouteID}}, nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func Test{{.ModuleCapital}}Controller_List(t *testing.T) {
	app := setup{{.ModuleCapital}}TestApp()

	req := httptest.NewRequest(http.MethodGet, "/{{.ModulePlural}}/", nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func Test{{.ModuleCapital}}Controller_Update(t *testing.T) {
	app := setup{{.ModuleCapital}}TestApp()

	body, _ := json.Marshal(requests.{{.UpdateRequest}}{
		Name: "Updated{{.ModuleCapital}}",
	})

	req := httptest.NewRequest(http.MethodPut, "/{{.ModulePlural}}/"+{{.RouteID}}, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func Test{{.ModuleCapital}}Controller_Delete(t *testing.T) {
	app := setup{{.ModuleCapital}}TestApp()

	req := httptest.NewRequest(http.MethodDelete, "/{{.ModulePlural}}/"+{{.RouteID}}, nil)

	resp, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
`

const serviceTestTemplate = `package services_test

import (
	"testing"

	"{{.ModuleName}}/internal/models"
	"{{.ModuleName}}/internal/repositories"
	"{{.ModuleName}}/internal/requests"
	"{{.ModuleName}}/internal/services"

	"github.com/stretchr/testify/assert"
	{{if .UsesUUID}}"github.com/google/uuid"
	{{end}}
	"gorm.io/gorm"
)

// Mock{{.ModuleCapital}}Repository is a mock implementation of {{.ModuleCapital}}Repository
type Mock{{.ModuleCapital}}Repository struct {
	Data map[{{.IDType}}]*models.{{.ModuleCapital}}
}

func NewMock{{.ModuleCapital}}Repository() *Mock{{.ModuleCapital}}Repository {
	return &Mock{{.ModuleCapital}}Repository{
		Data: make(map[{{.IDType}}]*models.{{.ModuleCapital}}),
	}
}

func (m *Mock{{.ModuleCapital}}Repository) FindAll() ([]models.{{.ModuleCapital}}, error) {
	var result []models.{{.ModuleCapital}}
	for _, v := range m.Data {
		result = append(result, *v)
	}
	return result, nil
}

func (m *Mock{{.ModuleCapital}}Repository) FindByID(id {{.IDType}}) (*models.{{.ModuleCapital}}, error) {
	if v, ok := m.Data[id]; ok {
		return v, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *Mock{{.ModuleCapital}}Repository) Create(entity *models.{{.ModuleCapital}}) error {
	entity.ID = {{.NextID}}
	m.Data[entity.ID] = entity
	return nil
}

func (m *Mock{{.ModuleCapital}}Repository) Update(entity *models.{{.ModuleCapital}}) error {
	if _, ok := m.Data[entity.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.Data[entity.ID] = entity
	return nil
}

func (m *Mock{{.ModuleCapital}}Repository) Delete(id {{.IDType}}) error {
	if _, ok := m.Data[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.Data, id)
	return nil
}

// Verify Mock{{.ModuleCapital}}Repository implements repositories.{{.ModuleCapital}}Repository
var _ repositories.{{.ModuleCapital}}Repository = (*Mock{{.ModuleCapital}}Repository)(nil)

func Test{{.ModuleCapital}}Service_Create(t *testing.T) {
	repo := NewMock{{.ModuleCapital}}Repository()
	service := services.New{{.ModuleCapital}}Service(repo)

	req := &requests.{{.CreateRequest}}{Name: "Test{{.ModuleCapital}}"}

	res, err := service.Create(req)

	assert.Nil(t, err)
	assert.Equal(t, "Test{{.ModuleCapital}}", res.Name)
	assert.NotZero(t, res.ID)
}

func Test{{.ModuleCapital}}Service_Get(t *testing.T) {
	repo := NewMock{{.ModuleCapital}}Repository()
	service := services.New{{.ModuleCapital}}Service(repo)

	// Create first
	created, _ := service.Create(&requests.{{.CreateRequest}}{Name: "Test{{.ModuleCapital}}"})

	// Get it
	res, err := service.Get(created.ID)

	assert.Nil(t, err)
	assert.Equal(t, "Test{{.ModuleCapital}}", res.Name)
	assert.Equal(t, created.ID, res.ID)
}

func Test{{.ModuleCapital}}Service_Get_NotFound(t *testing.T) {
	repo := NewMock{{.ModuleCapital}}Repository()
	service := services.New{{.ModuleCapital}}Service(repo)

	res, err := service.Get({{.MissingID}})

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test{{.ModuleCapital}}Service_Update(t *testing.T) {
	repo := NewMock{{.ModuleCapital}}Repository()
	service := services.New{{.ModuleCapital}}Service(repo)

	user, _ := service.Create(&requests.{{.CreateRequest}}{Name: "Old{{.ModuleCapital}}"})

	updateReq := &requests.{{.UpdateRequest}}{Name: "New{{.ModuleCapital}}"}
	updated, err := service.Update(user.ID, updateReq)

	assert.Nil(t, err)
	assert.Equal(t, "New{{.ModuleCapital}}", updated.Name)
}

func Test{{.ModuleCapital}}Service_Delete(t *testing.T) {
	repo := NewMock{{.ModuleCapital}}Repository()
	service := services.New{{.ModuleCapital}}Service(repo)

	user, _ := service.Create(&requests.{{.CreateRequest}}{Name: "DeleteMe"})

	err := service.Delete(user.ID)

	assert.Nil(t, err)
}
`

const repositoryTestTemplate = `package integration_test

import (
	"testing"

	"{{.ModuleName}}/internal/models"
	"{{.ModuleName}}/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setup{{.ModuleCapital}}TestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.{{.ModuleCapital}}{})
	return db
}

func Test{{.ModuleCapital}}Repository_Create(t *testing.T) {
	db := setup{{.ModuleCapital}}TestDB()
	repo := repositories.New{{.ModuleCapital}}Repository(db)

	entity := &models.{{.ModuleCapital}}{Name: "Test{{.ModuleCapital}}"}

	err := repo.Create(entity)

	assert.Nil(t, err)
	assert.NotZero(t, entity.ID)
}

func Test{{.ModuleCapital}}Repository_FindByID(t *testing.T) {
	db := setup{{.ModuleCapital}}TestDB()
	repo := repositories.New{{.ModuleCapital}}Repository(db)

	entity := &models.{{.ModuleCapital}}{Name: "Test{{.ModuleCapital}}"}
	repo.Create(entity)

	found, err := repo.FindByID(entity.ID)

	assert.Nil(t, err)
	assert.Equal(t, "Test{{.ModuleCapital}}", found.Name)
}

func Test{{.ModuleCapital}}Repository_FindAll(t *testing.T) {
	db := setup{{.ModuleCapital}}TestDB()
	repo := repositories.New{{.ModuleCapital}}Repository(db)

	repo.Create(&models.{{.ModuleCapital}}{Name: "{{.ModuleCapital}}1"})
	repo.Create(&models.{{.ModuleCapital}}{Name: "{{.ModuleCapital}}2"})

	all, err := repo.FindAll()

	assert.Nil(t, err)
	assert.Len(t, all, 2)
}

func Test{{.ModuleCapital}}Repository_Update(t *testing.T) {
	db := setup{{.ModuleCapital}}TestDB()
	repo := repositories.New{{.ModuleCapital}}Repository(db)

	entity := &models.{{.ModuleCapital}}{Name: "Original"}
	repo.Create(entity)

	entity.Name = "Updated"
	err := repo.Update(entity)

	assert.Nil(t, err)

	found, _ := repo.FindByID(entity.ID)
	assert.Equal(t, "Updated", found.Name)
}

func Test{{.ModuleCapital}}Repository_Delete(t *testing.T) {
	db := setup{{.ModuleCapital}}TestDB()
	repo := repositories.New{{.ModuleCapital}}Repository(db)

	entity := &models.{{.ModuleCapital}}{Name: "ToDelete"}
	repo.Create(entity)

	err := repo.Delete(entity.ID)

	assert.Nil(t, err)

	_, err = repo.FindByID(entity.ID)
	assert.NotNil(t, err)
}
`
