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

// BookingController handles HTTP requests for bookings
type BookingController struct {
	service services.BookingService
}

// NewBookingController creates a new booking controller
func NewBookingController(service services.BookingService) *BookingController {
	return &BookingController{service: service}
}

// CreateBooking godoc
// @Summary Create a new booking
// @Description Create a new field booking
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.BookingRequest true "Booking Request"
// @Success 201 {object} utils.Response{data=models.BookingResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /bookings [post]
func (ctrl *BookingController) CreateBooking(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req models.BookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	booking, err := ctrl.service.CreateBooking(userID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create booking", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Booking created successfully", booking)
}

// GetUserBookings godoc
// @Summary Get user bookings
// @Description Get all bookings for the authenticated user
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=[]models.BookingResponse}
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /bookings [get]
func (ctrl *BookingController) GetUserBookings(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	bookings, err := ctrl.service.GetUserBookings(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve bookings", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Bookings retrieved successfully", bookings)
}

// GetBookingByID godoc
// @Summary Get booking by ID
// @Description Get a booking by ID
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Success 200 {object} utils.Response{data=models.BookingResponse}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /bookings/{id} [get]
func (ctrl *BookingController) GetBookingByID(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid booking ID", err)
		return
	}

	booking, err := ctrl.service.GetBookingByID(uint(id), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Booking not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Booking retrieved successfully", booking)
}

// GetAllBookings godoc
// @Summary Get all bookings (Admin)
// @Description Get all bookings (admin only)
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=[]models.BookingResponse}
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /bookings/all [get]
func (ctrl *BookingController) GetAllBookings(c *gin.Context) {
	bookings, err := ctrl.service.GetAllBookings()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve bookings", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "All bookings retrieved successfully", bookings)
}
