package integration_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupCategoryTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.Category{})
	return db
}

func TestCategoryRepository_Create(t *testing.T) {
	db := setupCategoryTestDB()
	repo := repositories.NewCategoryRepository(db)

	entity := &models.Category{Name: "TestCategory"}

	err := repo.Create(entity)

	assert.Nil(t, err)
	assert.NotZero(t, entity.ID)
}

func TestCategoryRepository_FindByID(t *testing.T) {
	db := setupCategoryTestDB()
	repo := repositories.NewCategoryRepository(db)

	entity := &models.Category{Name: "TestCategory"}
	repo.Create(entity)

	found, err := repo.FindByID(entity.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestCategory", found.Name)
}

func TestCategoryRepository_FindAll(t *testing.T) {
	db := setupCategoryTestDB()
	repo := repositories.NewCategoryRepository(db)

	repo.Create(&models.Category{Name: "Category1"})
	repo.Create(&models.Category{Name: "Category2"})

	all, err := repo.FindAll()

	assert.Nil(t, err)
	assert.Len(t, all, 2)
}

func TestCategoryRepository_Update(t *testing.T) {
	db := setupCategoryTestDB()
	repo := repositories.NewCategoryRepository(db)

	entity := &models.Category{Name: "Original"}
	repo.Create(entity)

	entity.Name = "Updated"
	err := repo.Update(entity)

	assert.Nil(t, err)

	found, _ := repo.FindByID(entity.ID)
	assert.Equal(t, "Updated", found.Name)
}

func TestCategoryRepository_Delete(t *testing.T) {
	db := setupCategoryTestDB()
	repo := repositories.NewCategoryRepository(db)

	entity := &models.Category{Name: "ToDelete"}
	repo.Create(entity)

	err := repo.Delete(entity.ID)

	assert.Nil(t, err)

	_, err = repo.FindByID(entity.ID)
	assert.NotNil(t, err)
}
