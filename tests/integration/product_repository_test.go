package integration_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupProductTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.Product{})
	return db
}

func TestProductRepository_Create(t *testing.T) {
	db := setupProductTestDB()
	repo := repositories.NewProductRepository(db)

	entity := &models.Product{Name: "TestProduct"}

	err := repo.Create(entity)

	assert.Nil(t, err)
	assert.NotZero(t, entity.ID)
}

func TestProductRepository_FindByID(t *testing.T) {
	db := setupProductTestDB()
	repo := repositories.NewProductRepository(db)

	entity := &models.Product{Name: "TestProduct"}
	repo.Create(entity)

	found, err := repo.FindByID(entity.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestProduct", found.Name)
}

func TestProductRepository_FindAll(t *testing.T) {
	db := setupProductTestDB()
	repo := repositories.NewProductRepository(db)

	repo.Create(&models.Product{Name: "Product1"})
	repo.Create(&models.Product{Name: "Product2"})

	all, err := repo.FindAll()

	assert.Nil(t, err)
	assert.Len(t, all, 2)
}

func TestProductRepository_Update(t *testing.T) {
	db := setupProductTestDB()
	repo := repositories.NewProductRepository(db)

	entity := &models.Product{Name: "Original"}
	repo.Create(entity)

	entity.Name = "Updated"
	err := repo.Update(entity)

	assert.Nil(t, err)

	found, _ := repo.FindByID(entity.ID)
	assert.Equal(t, "Updated", found.Name)
}

func TestProductRepository_Delete(t *testing.T) {
	db := setupProductTestDB()
	repo := repositories.NewProductRepository(db)

	entity := &models.Product{Name: "ToDelete"}
	repo.Create(entity)

	err := repo.Delete(entity.ID)

	assert.Nil(t, err)

	_, err = repo.FindByID(entity.ID)
	assert.NotNil(t, err)
}
