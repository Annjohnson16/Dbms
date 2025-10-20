package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// User represents a user in the system
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null"`
	Phone     string    `json:"phone" gorm:"not null"`
	Password  string    `json:"-" gorm:"not null"`
	Role      string    `json:"role" gorm:"default:'user'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Bus represents a bus in the system
type Bus struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Name           string    `json:"name" gorm:"not null"`
	Type           string    `json:"type" gorm:"not null"` // AC, Non-AC, Sleeper, Semi-Sleeper
	TotalSeats     int       `json:"total_seats" gorm:"not null"`
	AvailableSeats int       `json:"available_seats" gorm:"not null"`
	Amenities      string    `json:"amenities"` // JSON string
	Fare           float64   `json:"fare" gorm:"not null"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Route represents a bus route
type Route struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	From     string    `json:"from" gorm:"not null"`
	To       string    `json:"to" gorm:"not null"`
	Distance int       `json:"distance" gorm:"not null"` // in kilometers
	Duration string    `json:"duration" gorm:"not null"` // e.g., "4h 30m"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BusStop represents a bus stop
type BusStop struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	RouteID  uint   `json:"route_id" gorm:"not null"`
	Route    Route  `json:"route" gorm:"foreignKey:RouteID"`
	Name     string `json:"name" gorm:"not null"`
	Time     string `json:"time" gorm:"not null"` // e.g., "08:30"
	Sequence int    `json:"sequence" gorm:"not null"`
}

// Schedule represents a bus schedule
type Schedule struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	BusID         uint      `json:"bus_id" gorm:"not null"`
	Bus           Bus       `json:"bus" gorm:"foreignKey:BusID"`
	RouteID       uint      `json:"route_id" gorm:"not null"`
	Route         Route     `json:"route" gorm:"foreignKey:RouteID"`
	DepartureTime string    `json:"departure_time" gorm:"not null"` // e.g., "08:00"
	ArrivalTime   string    `json:"arrival_time" gorm:"not null"`   // e.g., "12:30"
	Date          string    `json:"date" gorm:"not null"`           // YYYY-MM-DD
	Status        string    `json:"status" gorm:"default:'active'"` // active, cancelled, delayed
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Booking represents a ticket booking
type Booking struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	UserID         uint      `json:"user_id" gorm:"not null"`
	User           User      `json:"user" gorm:"foreignKey:UserID"`
	ScheduleID     uint      `json:"schedule_id" gorm:"not null"`
	Schedule       Schedule  `json:"schedule" gorm:"foreignKey:ScheduleID"`
	Seats          string    `json:"seats" gorm:"not null"` // JSON array of seat numbers
	TotalFare      float64   `json:"total_fare" gorm:"not null"`
	Status         string    `json:"status" gorm:"default:'confirmed'"` // confirmed, cancelled, completed
	PaymentStatus  string    `json:"payment_status" gorm:"default:'pending'"` // pending, completed, failed
	BookingDate    time.Time `json:"booking_date" gorm:"not null"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PassengerDetail represents passenger details for a booking
type PassengerDetail struct {
	ID         uint    `json:"id" gorm:"primaryKey"`
	BookingID  uint    `json:"booking_id" gorm:"not null"`
	Booking    Booking `json:"booking" gorm:"foreignKey:BookingID"`
	Name       string  `json:"name" gorm:"not null"`
	Age        int     `json:"age" gorm:"not null"`
	Gender     string  `json:"gender" gorm:"not null"` // male, female, other
	SeatNumber int     `json:"seat_number" gorm:"not null"`
}

// LoginRequest represents login request payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest represents registration request payload
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// SearchRequest represents bus search request
type SearchRequest struct {
	From string `json:"from" binding:"required"`
	To   string `json:"to" binding:"required"`
	Date string `json:"date" binding:"required"`
}

// BookingRequest represents booking request payload
type BookingRequest struct {
	ScheduleID       uint                   `json:"schedule_id" binding:"required"`
	Seats            []int                  `json:"seats" binding:"required"`
	PassengerDetails []PassengerDetailInput `json:"passenger_details" binding:"required"`
}

// PassengerDetailInput represents passenger detail input
type PassengerDetailInput struct {
	Name       string `json:"name" binding:"required"`
	Age        int    `json:"age" binding:"required"`
	Gender     string `json:"gender" binding:"required"`
	SeatNumber int    `json:"seat_number" binding:"required"`
}

// ScheduleWithDetails represents schedule with bus and route details
type ScheduleWithDetails struct {
	Schedule
	Bus   Bus   `json:"bus"`
	Route Route `json:"route"`
}

// Claims represents JWT claims
type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}
