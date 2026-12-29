package integration_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupUnitTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.Unit{})
	return db
}

func TestUnitRepository_Create(t *testing.T) {
	db := setupUnitTestDB()
	repo := repositories.NewUnitRepository(db)

	entity := &models.Unit{Name: "TestUnit"}

	err := repo.Create(entity)

	assert.Nil(t, err)
	assert.NotZero(t, entity.ID)
}

func TestUnitRepository_FindByID(t *testing.T) {
	db := setupUnitTestDB()
	repo := repositories.NewUnitRepository(db)

	entity := &models.Unit{Name: "TestUnit"}
	repo.Create(entity)

	found, err := repo.FindByID(entity.ID)

	assert.Nil(t, err)
	assert.Equal(t, "TestUnit", found.Name)
}

func TestUnitRepository_FindAll(t *testing.T) {
	db := setupUnitTestDB()
	repo := repositories.NewUnitRepository(db)

	repo.Create(&models.Unit{Name: "Unit1"})
	repo.Create(&models.Unit{Name: "Unit2"})

	all, err := repo.FindAll()

	assert.Nil(t, err)
	assert.Len(t, all, 2)
}

func TestUnitRepository_Update(t *testing.T) {
	db := setupUnitTestDB()
	repo := repositories.NewUnitRepository(db)

	entity := &models.Unit{Name: "Original"}
	repo.Create(entity)

	entity.Name = "Updated"
	err := repo.Update(entity)

	assert.Nil(t, err)

	found, _ := repo.FindByID(entity.ID)
	assert.Equal(t, "Updated", found.Name)
}

func TestUnitRepository_Delete(t *testing.T) {
	db := setupUnitTestDB()
	repo := repositories.NewUnitRepository(db)

	entity := &models.Unit{Name: "ToDelete"}
	repo.Create(entity)

	err := repo.Delete(entity.ID)

	assert.Nil(t, err)

	_, err = repo.FindByID(entity.ID)
	assert.NotNil(t, err)
}
