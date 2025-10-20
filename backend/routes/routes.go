package routes

import (
	"bus-management-system/handlers"
	"bus-management-system/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes configures all routes
func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Root route for welcome or status
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to the Bus Management API"})
	})
	// Public routes
	api := router.Group("/api/v1")
	{
		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", func(c *gin.Context) {
				handlers.Register(c, db)
			})
			auth.POST("/login", func(c *gin.Context) {
				handlers.Login(c, db)
			})
		}

		// Public bus routes
		api.POST("/buses/search", func(c *gin.Context) {
			handlers.SearchBuses(c, db)
		})
		api.GET("/routes", func(c *gin.Context) {
			handlers.GetRoutes(c, db)
		})
		api.GET("/routes/:routeId/stops", func(c *gin.Context) {
			handlers.GetBusStops(c, db)
		})
		api.GET("/schedules/:scheduleId", func(c *gin.Context) {
			handlers.GetScheduleDetails(c, db)
		})

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(db))
		{
			// User profile
			protected.GET("/profile", handlers.GetProfile)

			// Booking routes
			bookings := protected.Group("/bookings")
			{
				// register root without trailing slash to avoid redirect behavior
				bookings.POST("", func(c *gin.Context) {
					handlers.CreateBooking(c, db)
				})
				bookings.GET("", func(c *gin.Context) {
					handlers.GetUserBookings(c, db)
				})
				bookings.GET(":id", func(c *gin.Context) {
					handlers.GetBooking(c, db)
				})
				bookings.PUT("/:id/cancel", func(c *gin.Context) {
					handlers.CancelBooking(c, db)
				})
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				// Bus management
				buses := admin.Group("/buses")
				{
					buses.GET("", func(c *gin.Context) {
						handlers.GetBuses(c, db)
					})
					buses.POST("", func(c *gin.Context) {
						handlers.CreateBus(c, db)
					})
					buses.PUT(":id", func(c *gin.Context) {
						handlers.UpdateBus(c, db)
					})
					buses.DELETE(":id", func(c *gin.Context) {
						handlers.DeleteBus(c, db)
					})
				}

				// Booking management
				bookings := admin.Group("/bookings")
				{
					bookings.GET("", func(c *gin.Context) {
						handlers.GetAllBookings(c, db)
					})
					bookings.PUT("/:id/status", func(c *gin.Context) {
						handlers.UpdateBookingStatus(c, db)
					})
				}
			}
		}
	}

	// Health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "OK", "message": "Bus Management System API is running"})
	})
}


