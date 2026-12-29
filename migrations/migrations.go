package migrations

import (
	"gorm.io/gorm"
	"unit-test/internal/models"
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
