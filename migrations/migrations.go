package migrations

import (
	"github.com/Phatthanaphone/go-structure/internal/models"
	"gorm.io/gorm"
)

func MigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Category{},
		&models.Example{},
		&models.Product{},
		&models.Unit{},
		&models.User{},
	)
}
