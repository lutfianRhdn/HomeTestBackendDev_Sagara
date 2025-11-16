package services

import (
	"errors"
	"fmt"
	"time"

	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"

	"gorm.io/gorm"
)

// PaymentService handles business logic for payments
type PaymentService interface {
	ProcessPayment(userID uint, req *models.PaymentRequest) (*models.PaymentResponse, error)
	GetPaymentByID(id uint) (*models.PaymentResponse, error)
	GetAllPayments() ([]models.PaymentResponse, error)
}

type paymentService struct {
	paymentRepo repositories.PaymentRepository
	bookingRepo repositories.BookingRepository
}

// NewPaymentService creates a new payment service
func NewPaymentService(paymentRepo repositories.PaymentRepository, bookingRepo repositories.BookingRepository) PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		bookingRepo: bookingRepo,
	}
}

// MockPaymentGateway simulates a payment gateway API
func (s *paymentService) mockPaymentGateway(amount float64, method string) (string, string, error) {
	// Simulate API call delay
	time.Sleep(100 * time.Millisecond)

	// Generate mock transaction ID
	transactionID := fmt.Sprintf("TXN-%d-%s", time.Now().Unix(), method)

	// Simulate 95% success rate
	if time.Now().Unix()%20 == 0 {
		return "", "", errors.New("payment gateway timeout")
	}

	return transactionID, models.PaymentStatusSuccess, nil
}

func (s *paymentService) ProcessPayment(userID uint, req *models.PaymentRequest) (*models.PaymentResponse, error) {
	booking, err := s.bookingRepo.FindByIDWithRelations(req.BookingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("booking not found")
		}
		return nil, err
	}

	// Verify ownership
	if booking.UserID != userID {
		return nil, errors.New("unauthorized: you can only pay for your own bookings")
	}

	// Validate booking status
	if booking.Status == models.BookingStatusPaid {
		return nil, errors.New("booking has already been paid")
	}

	if booking.Status == models.BookingStatusCancelled {
		return nil, errors.New("cannot pay for cancelled booking")
	}

	existingPayment, err := s.paymentRepo.FindByBookingID(req.BookingID)
	if err == nil && existingPayment != nil {
		return nil, errors.New("payment already exists for this booking")
	}

	// Process payment through mock gateway
	transactionID, status, err := s.mockPaymentGateway(booking.TotalPrice, req.PaymentMethod)
	if err != nil {
		return nil, fmt.Errorf("payment processing failed: %v", err)
	}

	payment := &models.Payment{
		BookingID:     req.BookingID,
		Amount:        booking.TotalPrice,
		PaymentMethod: req.PaymentMethod,
		Status:        status,
		TransactionID: transactionID,
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	// Update booking status to PAID
	booking.Status = models.BookingStatusPaid
	if err := s.bookingRepo.Update(booking); err != nil {
		return nil, err
	}

	return &models.PaymentResponse{
		ID:            payment.ID,
		BookingID:     payment.BookingID,
		Amount:        payment.Amount,
		PaymentMethod: payment.PaymentMethod,
		Status:        payment.Status,
		TransactionID: payment.TransactionID,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *paymentService) GetPaymentByID(id uint) (*models.PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	return &models.PaymentResponse{
		ID:            payment.ID,
		BookingID:     payment.BookingID,
		Amount:        payment.Amount,
		PaymentMethod: payment.PaymentMethod,
		Status:        payment.Status,
		TransactionID: payment.TransactionID,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *paymentService) GetAllPayments() ([]models.PaymentResponse, error) {
	payments, err := s.paymentRepo.GetAll()
	if err != nil {
		return nil, err
	}

	responses := make([]models.PaymentResponse, len(payments))
	for i, payment := range payments {
		responses[i] = models.PaymentResponse{
			ID:            payment.ID,
			BookingID:     payment.BookingID,
			Amount:        payment.Amount,
			PaymentMethod: payment.PaymentMethod,
			Status:        payment.Status,
			TransactionID: payment.TransactionID,
			CreatedAt:     payment.CreatedAt,
		}
	}

	return responses, nil
}
