package models

import (
	"time"

	"gorm.io/gorm"
)

// Payment status constants
const (
	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusFailed  = "FAILED"
	PaymentStatusPending = "PENDING"
)

// Payment represents a payment transaction
type Payment struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	BookingID     uint           `gorm:"not null;uniqueIndex" json:"booking_id"`
	Amount        float64        `gorm:"not null" json:"amount"`
	PaymentMethod string         `gorm:"not null" json:"payment_method"`
	Status        string         `gorm:"default:'PENDING'" json:"status"`
	TransactionID string         `gorm:"uniqueIndex" json:"transaction_id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Booking Booking `gorm:"foreignKey:BookingID" json:"booking,omitempty"`
}

// PaymentRequest represents the request body for creating a payment
type PaymentRequest struct {
	BookingID     uint   `json:"booking_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

// PaymentResponse represents payment with related data
type PaymentResponse struct {
	ID            uint      `json:"id"`
	BookingID     uint      `json:"booking_id"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"payment_method"`
	Status        string    `json:"status"`
	TransactionID string    `json:"transaction_id"`
	CreatedAt     time.Time `json:"created_at"`
}
