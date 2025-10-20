package handlers

import (
	"bus-management-system/models"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CreateBooking handles ticket booking
func CreateBooking(c *gin.Context, db *gorm.DB) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userModel := user.(models.User)

	var req models.BookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate schedule exists
	var schedule models.Schedule
	if err := db.Where("id = ?", req.ScheduleID).
		Preload("Bus").
		First(&schedule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Schedule not found"})
		return
	}

	// Validate seats availability
	if len(req.Seats) != len(req.PassengerDetails) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Number of seats and passenger details must match"})
		return
	}

	// Check if seats are available
	if schedule.Bus.AvailableSeats < len(req.Seats) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Not enough seats available"})
		return
	}

	// Start transaction
	tx := db.Begin()

	// Create booking
	seatsJSON, _ := json.Marshal(req.Seats)
	booking := models.Booking{
		UserID:        userModel.ID,
		ScheduleID:    req.ScheduleID,
		Seats:         string(seatsJSON),
		TotalFare:     float64(len(req.Seats)) * schedule.Bus.Fare,
		Status:        "confirmed",
		PaymentStatus: "pending",
		BookingDate:   time.Now(),
	}

	if err := tx.Create(&booking).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// Create passenger details
	for _, passenger := range req.PassengerDetails {
		passengerDetail := models.PassengerDetail{
			BookingID:  booking.ID,
			Name:       passenger.Name,
			Age:        passenger.Age,
			Gender:     passenger.Gender,
			SeatNumber: passenger.SeatNumber,
		}
		if err := tx.Create(&passengerDetail).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create passenger details"})
			return
		}
	}

	// Update available seats
	if err := tx.Model(&schedule.Bus).Update("available_seats", gorm.Expr("available_seats - ?", len(req.Seats))).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update seat availability"})
		return
	}

	// Commit transaction
	tx.Commit()

	// Load booking with related data
	db.Preload("Schedule").Preload("Schedule.Bus").Preload("Schedule.Route").Preload("PassengerDetails").First(&booking, booking.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Booking created successfully",
		"booking": booking,
	})
}

// GetUserBookings returns bookings for the authenticated user
func GetUserBookings(c *gin.Context, db *gorm.DB) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userModel := user.(models.User)

	var bookings []models.Booking
	if err := db.Where("user_id = ?", userModel.ID).
		Preload("Schedule").
		Preload("Schedule.Bus").
		Preload("Schedule.Route").
		Preload("PassengerDetails").
		Order("booking_date DESC").
		Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Bookings fetched successfully",
		"bookings": bookings,
	})
}

// GetBooking returns a specific booking
func GetBooking(c *gin.Context, db *gorm.DB) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userModel := user.(models.User)

	bookingIDStr := c.Param("id")
	bookingID, err := strconv.ParseUint(bookingIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	var booking models.Booking
	if err := db.Where("id = ? AND user_id = ?", uint(bookingID), userModel.ID).
		Preload("Schedule").
		Preload("Schedule.Bus").
		Preload("Schedule.Route").
		Preload("PassengerDetails").
		First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking fetched successfully",
		"booking": booking,
	})
}

// CancelBooking cancels a booking
func CancelBooking(c *gin.Context, db *gorm.DB) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userModel := user.(models.User)

	bookingIDStr := c.Param("id")
	bookingID, err := strconv.ParseUint(bookingIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	var booking models.Booking
	if err := db.Where("id = ? AND user_id = ?", uint(bookingID), userModel.ID).
		Preload("Schedule").
		Preload("Schedule.Bus").
		First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// Check if booking can be cancelled
	if booking.Status == "cancelled" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Booking is already cancelled"})
		return
	}

	// Check if booking date is in the past
	scheduleDate, _ := time.Parse("2006-01-02", booking.Schedule.Date)
	if scheduleDate.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot cancel past bookings"})
		return
	}

	// Start transaction
	tx := db.Begin()

	// Parse seats
	var seats []int
	json.Unmarshal([]byte(booking.Seats), &seats)

	// Update booking status
	if err := tx.Model(&booking).Update("status", "cancelled").Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel booking"})
		return
	}

	// Update available seats
	if err := tx.Model(&booking.Schedule.Bus).Update("available_seats", gorm.Expr("available_seats + ?", len(seats))).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update seat availability"})
		return
	}

	// Commit transaction
	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking cancelled successfully",
	})
}

// Admin: GetAllBookings returns all bookings
func GetAllBookings(c *gin.Context, db *gorm.DB) {
	var bookings []models.Booking
	if err := db.Preload("User").
		Preload("Schedule").
		Preload("Schedule.Bus").
		Preload("Schedule.Route").
		Preload("PassengerDetails").
		Order("booking_date DESC").
		Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "All bookings fetched successfully",
		"bookings": bookings,
	})
}

// Admin: UpdateBookingStatus updates booking status
func UpdateBookingStatus(c *gin.Context, db *gorm.DB) {
	bookingIDStr := c.Param("id")
	bookingID, err := strconv.ParseUint(bookingIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	var req struct {
		Status        string `json:"status" binding:"required"`
		PaymentStatus string `json:"payment_status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var booking models.Booking
	if err := db.First(&booking, uint(bookingID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	updates := map[string]interface{}{
		"status": req.Status,
	}
	if req.PaymentStatus != "" {
		updates["payment_status"] = req.PaymentStatus
	}

	if err := db.Model(&booking).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking status updated successfully",
	})
}





