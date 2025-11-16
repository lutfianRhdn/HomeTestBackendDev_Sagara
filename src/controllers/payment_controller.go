package controllers

import (
	"net/http"
	"strconv"

	"HomeTestBackendDev_Sagara/pkg/utils"
	"HomeTestBackendDev_Sagara/src/middleware"
	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/services"

	"github.com/gin-gonic/gin"
)

// PaymentController handles HTTP requests for payments
type PaymentController struct {
	service services.PaymentService
}

// NewPaymentController creates a new payment controller
func NewPaymentController(service services.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

// ProcessPayment godoc
// @Summary Process payment
// @Description Process payment for a booking
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.PaymentRequest true "Payment Request"
// @Success 200 {object} utils.Response{data=models.PaymentResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /payments [post]
func (ctrl *PaymentController) ProcessPayment(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req models.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	payment, err := ctrl.service.ProcessPayment(userID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Payment processing failed", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment processed successfully", payment)
}

// GetPaymentByID godoc
// @Summary Get payment by ID
// @Description Get a payment by ID
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Payment ID"
// @Success 200 {object} utils.Response{data=models.PaymentResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /payments/{id} [get]
func (ctrl *PaymentController) GetPaymentByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	payment, err := ctrl.service.GetPaymentByID(uint(id))
	if err != nil {
		utils.NotFoundResponse(c, "Payment not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment retrieved successfully", payment)
}

// GetAllPayments godoc
// @Summary Get all payments (Admin)
// @Description Get all payments (admin only)
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=[]models.PaymentResponse}
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /payments/all [get]
func (ctrl *PaymentController) GetAllPayments(c *gin.Context) {
	payments, err := ctrl.service.GetAllPayments()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve payments", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "All payments retrieved successfully", payments)
}
