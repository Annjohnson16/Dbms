package database

import (
	"bus-management-system/config"
	"bus-management-system/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitializeDB initializes the database connection
func InitializeDB() (*gorm.DB, error) {
	dbConfig := config.GetDatabaseConfig()
	
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	DB = db
	log.Println("Database connected successfully")
	return db, nil
}

// RunMigrations runs database migrations
func RunMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
		&models.Bus{},
		&models.Route{},
		&models.BusStop{},
		&models.Schedule{},
		&models.Booking{},
		&models.PassengerDetail{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// SeedData seeds the database with initial data
func SeedData(db *gorm.DB) error {
	// Check if data already exists
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		log.Println("Data already seeded, skipping...")
		return nil
	}

	// Create sample routes
	routes := []models.Route{
		{From: "New York", To: "Boston", Distance: 350, Duration: "4h 30m"},
		{From: "New York", To: "Philadelphia", Distance: 200, Duration: "2h 45m"},
		{From: "Boston", To: "Philadelphia", Distance: 450, Duration: "5h 15m"},
		{From: "Philadelphia", To: "Washington DC", Distance: 280, Duration: "3h 30m"},
		{From: "Washington DC", To: "New York", Distance: 380, Duration: "4h 45m"},
	}

	for _, route := range routes {
		if err := db.Create(&route).Error; err != nil {
			log.Printf("Error creating route: %v", err)
		}
	}

	// Create sample buses
	buses := []models.Bus{
		{Name: "City Express", Type: "AC", TotalSeats: 45, AvailableSeats: 45, Amenities: `["WiFi", "Charging Points", "Water Bottle", "Blanket"]`, Fare: 1200.0},
		{Name: "Travel Line", Type: "Non-AC", TotalSeats: 50, AvailableSeats: 50, Amenities: `["Water Bottle", "Snacks"]`, Fare: 800.0},
		{Name: "Comfort Plus", Type: "Sleeper", TotalSeats: 36, AvailableSeats: 36, Amenities: `["WiFi", "Charging Points", "Blanket", "Pillow", "Snacks"]`, Fare: 1800.0},
		{Name: "Budget Bus", Type: "Non-AC", TotalSeats: 50, AvailableSeats: 50, Amenities: `["Water Bottle"]`, Fare: 600.0},
	}

	for _, bus := range buses {
		if err := db.Create(&bus).Error; err != nil {
			log.Printf("Error creating bus: %v", err)
		}
	}

	// Create sample bus stops for first route
	var route models.Route
	db.First(&route, "\"from\" = ? AND \"to\" = ?", "New York", "Boston")
	
	busStops := []models.BusStop{
		{RouteID: route.ID, Name: "Downtown Terminal", Time: "08:00", Sequence: 1},
		{RouteID: route.ID, Name: "Central Mall", Time: "08:30", Sequence: 2},
		{RouteID: route.ID, Name: "University Stop", Time: "09:00", Sequence: 3},
		{RouteID: route.ID, Name: "Airport Junction", Time: "09:45", Sequence: 4},
	}

	for _, stop := range busStops {
		if err := db.Create(&stop).Error; err != nil {
			log.Printf("Error creating bus stop: %v", err)
		}
	}

	// Create sample schedules
	var bus1, bus2, bus3 models.Bus
	db.First(&bus1, "name = ?", "City Express")
	db.First(&bus2, "name = ?", "Travel Line")
	db.First(&bus3, "name = ?", "Comfort Plus")

	schedules := []models.Schedule{
		{BusID: bus1.ID, RouteID: route.ID, DepartureTime: "08:00", ArrivalTime: "12:30", Date: "2024-01-20", Status: "active"},
		{BusID: bus2.ID, RouteID: route.ID, DepartureTime: "14:00", ArrivalTime: "18:30", Date: "2024-01-20", Status: "active"},
		{BusID: bus3.ID, RouteID: route.ID, DepartureTime: "22:00", ArrivalTime: "02:30", Date: "2024-01-20", Status: "active"},
	}

	for _, schedule := range schedules {
		if err := db.Create(&schedule).Error; err != nil {
			log.Printf("Error creating schedule: %v", err)
		}
	}

	log.Println("Database seeded successfully")
	return nil
}





