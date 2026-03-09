package main

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Rider struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Phone           string     `json:"phone"`
	PasswordHash    string     `json:"-"`
	VehicleType     string     `json:"vehicle_type"`
	VehicleNumber   string     `json:"vehicle_number"`
	LicenseNumber   string     `json:"license_number"`
	IsActive        bool       `json:"is_active"`
	CurrentLatitude *float64   `json:"current_latitude,omitempty"`
	CurrentLongitude *float64  `json:"current_longitude,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Ride struct {
	ID        uuid.UUID `json:"id"`
	RiderID   uuid.UUID `json:"rider_id"`
	Status    string    `json:"status"` // available, booked, completed, cancelled
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Booking struct {
	ID              uuid.UUID  `json:"id"`
	CustomerID      uuid.UUID  `json:"customer_id"`
	RideID          uuid.UUID  `json:"ride_id"`
	PickupLocation  string     `json:"pickup_location"`
	DropoffLocation string     `json:"dropoff_location"`
	PickupLatitude  *float64   `json:"pickup_latitude,omitempty"`
	PickupLongitude *float64   `json:"pickup_longitude,omitempty"`
	DropoffLatitude *float64   `json:"dropoff_latitude,omitempty"`
	DropoffLongitude *float64  `json:"dropoff_longitude,omitempty"`
	Status          string     `json:"status"` // pending, confirmed, in_progress, completed, cancelled
	Fare            *float64   `json:"fare,omitempty"`
	Distance        *float64   `json:"distance,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RiderRegisterRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Password      string `json:"password"`
	VehicleType   string `json:"vehicle_type"`
	VehicleNumber string `json:"vehicle_number"`
	LicenseNumber string `json:"license_number"`
}

type BookingRequest struct {
	CustomerID      string   `json:"customer_id"`
	PickupLocation  string   `json:"pickup_location"`
	DropoffLocation string   `json:"dropoff_location"`
	PickupLatitude  *float64 `json:"pickup_latitude,omitempty"`
	PickupLongitude *float64 `json:"pickup_longitude,omitempty"`
	DropoffLatitude *float64 `json:"dropoff_latitude,omitempty"`
	DropoffLongitude *float64 `json:"dropoff_longitude,omitempty"`
}

type ActivateRideRequest struct {
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}
