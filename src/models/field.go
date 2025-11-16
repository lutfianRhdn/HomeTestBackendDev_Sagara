package models

import (
	"time"

	"gorm.io/gorm"
)

// Field represents a sports field/venue
type Field struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"not null" json:"name"`
	PricePerHour float64        `gorm:"not null" json:"price_per_hour"`
	Location     string         `gorm:"not null" json:"location"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// FieldRequest represents the request body for creating/updating a field
type FieldRequest struct {
	Name         string  `json:"name" binding:"required"`
	PricePerHour float64 `json:"price_per_hour" binding:"required,gt=0"`
	Location     string  `json:"location" binding:"required"`
}
