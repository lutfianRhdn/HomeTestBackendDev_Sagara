package models

import (
	"time"

	"gorm.io/gorm"
)

// Booking status constants
const (
	BookingStatusPending   = "PENDING"
	BookingStatusPaid      = "PAID"
	BookingStatusCancelled = "CANCELLED"
)

// Booking represents a field booking
type Booking struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null;index" json:"user_id"`
	FieldID    uint           `gorm:"not null;index" json:"field_id"`
	StartTime  time.Time      `gorm:"not null;index" json:"start_time"`
	EndTime    time.Time      `gorm:"not null;index" json:"end_time"`
	TotalPrice float64        `gorm:"not null" json:"total_price"`
	Status     string         `gorm:"default:'PENDING'" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User  User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Field Field `gorm:"foreignKey:FieldID" json:"field,omitempty"`
}

// BookingRequest represents the request body for creating a booking
type BookingRequest struct {
	FieldID   uint      `json:"field_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
}

// BookingResponse represents booking with related data
type BookingResponse struct {
	ID         uint      `json:"id"`
	UserID     uint      `json:"user_id"`
	FieldID    uint      `json:"field_id"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	TotalPrice float64   `json:"total_price"`
	Status     string    `json:"status"`
	Field      Field     `json:"field"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
