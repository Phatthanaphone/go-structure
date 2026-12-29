package integration_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupExampleTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.Example{})
	return db
}

func TestExampleRepository_Create(t *testing.T) {
	db := setupExampleTestDB()
	repo := repositories.NewExampleRepository(db)

	entity := &models.Example{Name: "TestExample"}

	err := repo.Create(entity)

	assert.Nil(t, err)
	assert.NotZero(t, entity.ID)
}

func TestExampleRepository_FindByID(t *testing.T) {
	db := setupExampleTestDB()
	repo := repositories.NewExampleRepository(db)

	entity := &models.Example{Name: "TestExample"}
	repo.Create(entity)

	found, err := repo.FindByID(entity.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestExample", found.Name)
}

func TestExampleRepository_FindAll(t *testing.T) {
	db := setupExampleTestDB()
	repo := repositories.NewExampleRepository(db)

	repo.Create(&models.Example{Name: "Example1"})
	repo.Create(&models.Example{Name: "Example2"})

	all, err := repo.FindAll()

	assert.Nil(t, err)
	assert.Len(t, all, 2)
}

func TestExampleRepository_Update(t *testing.T) {
	db := setupExampleTestDB()
	repo := repositories.NewExampleRepository(db)

	entity := &models.Example{Name: "Original"}
	repo.Create(entity)

	entity.Name = "Updated"
	err := repo.Update(entity)

	assert.Nil(t, err)

	found, _ := repo.FindByID(entity.ID)
	assert.Equal(t, "Updated", found.Name)
}

func TestExampleRepository_Delete(t *testing.T) {
	db := setupExampleTestDB()
	repo := repositories.NewExampleRepository(db)

	entity := &models.Example{Name: "ToDelete"}
	repo.Create(entity)

	err := repo.Delete(entity.ID)

	assert.Nil(t, err)

	_, err = repo.FindByID(entity.ID)
	assert.NotNil(t, err)
}
