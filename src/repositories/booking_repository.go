package repositories

import (
	"time"

	"HomeTestBackendDev_Sagara/src/models"

	"gorm.io/gorm"
)

// BookingRepository handles database operations for bookings
type BookingRepository interface {
	Create(booking *models.Booking) error
	FindByID(id uint) (*models.Booking, error)
	FindByIDWithRelations(id uint) (*models.Booking, error)
	FindByUserID(userID uint) ([]models.Booking, error)
	GetAll() ([]models.Booking, error)
	Update(booking *models.Booking) error
	CheckOverlap(fieldID uint, startTime, endTime time.Time, excludeBookingID *uint) (bool, error)
}

type bookingRepository struct {
	db *gorm.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) FindByID(id uint) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.First(&booking, id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) FindByIDWithRelations(id uint) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.Preload("Field").Preload("User").First(&booking, id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) FindByUserID(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Preload("Field").Where("user_id = ?", userID).Order("start_time DESC").Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) GetAll() ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Preload("Field").Preload("User").Order("start_time DESC").Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) Update(booking *models.Booking) error {
	return r.db.Save(booking).Error
}

// CheckOverlap validates booking time slot availability
func (r *bookingRepository) CheckOverlap(fieldID uint, startTime, endTime time.Time, excludeBookingID *uint) (bool, error) {
	query := r.db.Model(&models.Booking{}).
		Where("field_id = ?", fieldID).
		Where("status != ?", models.BookingStatusCancelled).
		Where("(start_time < ? AND end_time > ?) OR (start_time < ? AND end_time > ?) OR (start_time >= ? AND end_time <= ?)",
			endTime, startTime,
			endTime, endTime,
			startTime, endTime)

	if excludeBookingID != nil {
		query = query.Where("id != ?", *excludeBookingID)
	}

	var count int64
	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
