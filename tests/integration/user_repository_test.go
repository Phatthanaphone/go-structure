package integration_test

import (
	"testing"

	"github.com/Phatthanaphone/go-structure/internal/models"
	"github.com/Phatthanaphone/go-structure/internal/repositories"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/stretchr/testify/assert"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB()
	repo := repositories.NewUserRepository(db)

	user := &models.User{Name: "John"}

	err := repo.Create(user)

	assert.Nil(t, err)
	assert.NotZero(t, user.ID)
}

func TestUserRepository_FindByID(t *testing.T) {
	db := setupTestDB()
	repo := repositories.NewUserRepository(db)

	user := &models.User{Name: "John"}
	repo.Create(user)

	found, err := repo.FindByID(user.ID)

	assert.Nil(t, err)
	assert.Equal(t, "John", found.Name)
}
