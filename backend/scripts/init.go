package main

import (
	"bus-management-system/config"
	"bus-management-system/database"
	"fmt"
	"log"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Initialize database
	db, err := database.InitializeDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run database migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Seed initial data
	if err := database.SeedData(db); err != nil {
		log.Fatal("Failed to seed data:", err)
	}

	fmt.Println("Database initialized successfully!")
	fmt.Println("Admin account created:")
	fmt.Println("Email: admin@busbook.com")
	fmt.Println("Password: admin123")
}





