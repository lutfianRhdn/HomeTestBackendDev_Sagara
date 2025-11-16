package models

import (
	"time"

	"gorm.io/gorm"
)

// Role represents the role model
type Role struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"uniqueIndex;not null" json:"name"` // user, admin
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Common role constants
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)
