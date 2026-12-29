package models

import (
	"time"

	"gorm.io/gorm"
)

// Unit represents the unit entity.
type Unit struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:255;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName specifies the table name for Unit model.
func (Unit) TableName() string {
	return "units"
}
