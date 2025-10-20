package handlers

import (
	"bus-management-system/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SearchBuses handles bus search
func SearchBuses(c *gin.Context, db *gorm.DB) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find route
	var route models.Route
	if err := db.Where("\"from\" = ? AND \"to\" = ?", req.From, req.To).First(&route).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No route found between the specified cities"})
		return
	}

	// Find schedules for the route and date
	var schedules []models.Schedule
	if err := db.Where("route_id = ? AND date = ? AND status = ?", route.ID, req.Date, "active").
		Preload("Bus").
		Preload("Route").
		Find(&schedules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch schedules"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Buses found",
		"route":     route,
		"schedules": schedules,
	})
}

// GetRoutes returns all available routes
func GetRoutes(c *gin.Context, db *gorm.DB) {
	var routes []models.Route
	if err := db.Find(&routes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch routes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Routes fetched successfully",
		"routes":  routes,
	})
}

// GetBuses returns all buses
func GetBuses(c *gin.Context, db *gorm.DB) {
	var buses []models.Bus
	if err := db.Find(&buses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch buses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Buses fetched successfully",
		"buses":   buses,
	})
}

// GetBusStops returns bus stops for a route
func GetBusStops(c *gin.Context, db *gorm.DB) {
	routeIDStr := c.Param("routeId")
	routeID, err := strconv.ParseUint(routeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid route ID"})
		return
	}

	var busStops []models.BusStop
	if err := db.Where("route_id = ?", uint(routeID)).Order("sequence ASC").Find(&busStops).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bus stops"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Bus stops fetched successfully",
		"bus_stops": busStops,
	})
}

// GetScheduleDetails returns detailed schedule information
func GetScheduleDetails(c *gin.Context, db *gorm.DB) {
	scheduleIDStr := c.Param("scheduleId")
	scheduleID, err := strconv.ParseUint(scheduleIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid schedule ID"})
		return
	}

	var schedule models.Schedule
	if err := db.Where("id = ?", uint(scheduleID)).
		Preload("Bus").
		Preload("Route").
		First(&schedule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Schedule not found"})
		return
	}

	// Get bus stops for the route
	var busStops []models.BusStop
	if err := db.Where("route_id = ?", schedule.RouteID).Order("sequence ASC").Find(&busStops).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bus stops"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Schedule details fetched successfully",
		"schedule":  schedule,
		"bus_stops": busStops,
	})
}

// Admin: CreateBus creates a new bus
func CreateBus(c *gin.Context, db *gorm.DB) {
	var bus models.Bus
	if err := c.ShouldBindJSON(&bus); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set available seats to total seats initially
	bus.AvailableSeats = bus.TotalSeats

	if err := db.Create(&bus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create bus"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Bus created successfully",
		"bus":     bus,
	})
}

// Admin: UpdateBus updates a bus
func UpdateBus(c *gin.Context, db *gorm.DB) {
	busIDStr := c.Param("id")
	busID, err := strconv.ParseUint(busIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bus ID"})
		return
	}

	var bus models.Bus
	if err := db.First(&bus, uint(busID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bus not found"})
		return
	}

	if err := c.ShouldBindJSON(&bus); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Save(&bus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update bus"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bus updated successfully",
		"bus":     bus,
	})
}

// Admin: DeleteBus deletes a bus
func DeleteBus(c *gin.Context, db *gorm.DB) {
	busIDStr := c.Param("id")
	busID, err := strconv.ParseUint(busIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bus ID"})
		return
	}

	if err := db.Delete(&models.Bus{}, uint(busID)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete bus"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bus deleted successfully",
	})
}





