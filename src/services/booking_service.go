package services

import (
	"errors"
	"time"

	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"

	"gorm.io/gorm"
)

// BookingService handles business logic for bookings
type BookingService interface {
	CreateBooking(userID uint, req *models.BookingRequest) (*models.BookingResponse, error)
	GetBookingByID(id uint, userID uint) (*models.BookingResponse, error)
	GetUserBookings(userID uint) ([]models.BookingResponse, error)
	GetAllBookings() ([]models.BookingResponse, error)
}

type bookingService struct {
	bookingRepo repositories.BookingRepository
	fieldRepo   repositories.FieldRepository
}

// NewBookingService creates a new booking service
func NewBookingService(bookingRepo repositories.BookingRepository, fieldRepo repositories.FieldRepository) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		fieldRepo:   fieldRepo,
	}
}

func (s *bookingService) CreateBooking(userID uint, req *models.BookingRequest) (*models.BookingResponse, error) {
	// Validate start and end time
	if req.EndTime.Before(req.StartTime) || req.EndTime.Equal(req.StartTime) {
		return nil, errors.New("end time must be after start time")
	}

	if req.StartTime.Before(time.Now()) {
		return nil, errors.New("start time cannot be in the past")
	}

	field, err := s.fieldRepo.FindByID(req.FieldID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("field not found")
		}
		return nil, err
	}

	// Check for overlapping bookings
	hasOverlap, err := s.bookingRepo.CheckOverlap(req.FieldID, req.StartTime, req.EndTime, nil)
	if err != nil {
		return nil, err
	}
	if hasOverlap {
		return nil, errors.New("field is already booked for the selected time slot")
	}

	// Calculate total price
	duration := req.EndTime.Sub(req.StartTime).Hours()
	totalPrice := duration * field.PricePerHour

	booking := &models.Booking{
		UserID:     userID,
		FieldID:    req.FieldID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		TotalPrice: totalPrice,
		Status:     models.BookingStatusPending,
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		return nil, err
	}

	booking.Field = *field

	return &models.BookingResponse{
		ID:         booking.ID,
		UserID:     booking.UserID,
		FieldID:    booking.FieldID,
		StartTime:  booking.StartTime,
		EndTime:    booking.EndTime,
		TotalPrice: booking.TotalPrice,
		Status:     booking.Status,
		Field:      booking.Field,
		CreatedAt:  booking.CreatedAt,
		UpdatedAt:  booking.UpdatedAt,
	}, nil
}

func (s *bookingService) GetBookingByID(id uint, userID uint) (*models.BookingResponse, error) {
	booking, err := s.bookingRepo.FindByIDWithRelations(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("booking not found")
		}
		return nil, err
	}

	// Verify ownership
	if booking.UserID != userID {
		return nil, errors.New("unauthorized access to booking")
	}

	return &models.BookingResponse{
		ID:         booking.ID,
		UserID:     booking.UserID,
		FieldID:    booking.FieldID,
		StartTime:  booking.StartTime,
		EndTime:    booking.EndTime,
		TotalPrice: booking.TotalPrice,
		Status:     booking.Status,
		Field:      booking.Field,
		CreatedAt:  booking.CreatedAt,
		UpdatedAt:  booking.UpdatedAt,
	}, nil
}

func (s *bookingService) GetUserBookings(userID uint) ([]models.BookingResponse, error) {
	bookings, err := s.bookingRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.BookingResponse, len(bookings))
	for i, booking := range bookings {
		responses[i] = models.BookingResponse{
			ID:         booking.ID,
			UserID:     booking.UserID,
			FieldID:    booking.FieldID,
			StartTime:  booking.StartTime,
			EndTime:    booking.EndTime,
			TotalPrice: booking.TotalPrice,
			Status:     booking.Status,
			Field:      booking.Field,
			CreatedAt:  booking.CreatedAt,
			UpdatedAt:  booking.UpdatedAt,
		}
	}

	return responses, nil
}

func (s *bookingService) GetAllBookings() ([]models.BookingResponse, error) {
	bookings, err := s.bookingRepo.GetAll()
	if err != nil {
		return nil, err
	}

	responses := make([]models.BookingResponse, len(bookings))
	for i, booking := range bookings {
		responses[i] = models.BookingResponse{
			ID:         booking.ID,
			UserID:     booking.UserID,
			FieldID:    booking.FieldID,
			StartTime:  booking.StartTime,
			EndTime:    booking.EndTime,
			TotalPrice: booking.TotalPrice,
			Status:     booking.Status,
			Field:      booking.Field,
			CreatedAt:  booking.CreatedAt,
			UpdatedAt:  booking.UpdatedAt,
		}
	}

	return responses, nil
}
