package main

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type BookingHandler struct {
	db *sql.DB
}

func NewBookingHandler(db *sql.DB) *BookingHandler {
	return &BookingHandler{db: db}
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.CustomerID == "" || req.PickupLocation == "" || req.DropoffLocation == "" {
		http.Error(w, "Customer ID, pickup location, and dropoff location are required", http.StatusBadRequest)
		return
	}

	customerUUID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		http.Error(w, "Invalid customer ID.", http.StatusBadRequest)
		return
	}

	// Find an available ride
	var rideID uuid.UUID
	err = h.db.QueryRow(
		`SELECT r.id FROM rides r
		 JOIN riders rd ON r.rider_id = rd.id
		 WHERE r.status = 'available' AND rd.is_active = TRUE
		 LIMIT 1`,
	).Scan(&rideID)

	if err == sql.ErrNoRows {
		http.Error(w, "No available rides", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to find available ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Calculate fare (simple distance-based calculation)
	var fare float64
	var distance float64
	if req.PickupLatitude != nil && req.PickupLongitude != nil &&
		req.DropoffLatitude != nil && req.DropoffLongitude != nil {
		distance = calculateDistance(*req.PickupLatitude, *req.PickupLongitude,
			*req.DropoffLatitude, *req.DropoffLongitude)
		fare = distance * 10 // $10 per km
	} else {
		// Default fare if coordinates not provided
		fare = 50.0
		distance = 5.0
	}

	// Create booking
	var booking Booking
	err = h.db.QueryRow(
		`INSERT INTO bookings (customer_id, ride_id, pickup_location, dropoff_location, 
		 pickup_latitude, pickup_longitude, dropoff_latitude, dropoff_longitude, 
		 status, fare, distance) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'confirmed', $9, $10) 
		 RETURNING id, customer_id, ride_id, pickup_location, dropoff_location, 
		 pickup_latitude, pickup_longitude, dropoff_latitude, dropoff_longitude, 
		 status, fare, distance, created_at, updated_at`,
		customerUUID, rideID, req.PickupLocation, req.DropoffLocation,
		req.PickupLatitude, req.PickupLongitude, req.DropoffLatitude, req.DropoffLongitude,
		fare, distance,
	).Scan(&booking.ID, &booking.CustomerID, &booking.RideID, &booking.PickupLocation,
		&booking.DropoffLocation, &booking.PickupLatitude, &booking.PickupLongitude,
		&booking.DropoffLatitude, &booking.DropoffLongitude, &booking.Status,
		&booking.Fare, &booking.Distance, &booking.CreatedAt, &booking.UpdatedAt)

	if err != nil {
		http.Error(w, "Failed to create booking: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Update ride status to booked
	_, err = h.db.Exec(
		`UPDATE rides SET status = 'booked', updated_at = $1 WHERE id = $2`,
		time.Now(), rideID,
	)
	if err != nil {
		http.Error(w, "Failed to update ride status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(booking)
}

func (h *BookingHandler) GetCustomerBookings(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["customerId"]

	rows, err := h.db.Query(
		`SELECT id, customer_id, ride_id, pickup_location, dropoff_location, 
		 pickup_latitude, pickup_longitude, dropoff_latitude, dropoff_longitude, 
		 status, fare, distance, created_at, updated_at 
		 FROM bookings WHERE customer_id = $1 ORDER BY created_at DESC`,
		customerID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch bookings: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var bookings []Booking
	for rows.Next() {
		var booking Booking
		err := rows.Scan(
			&booking.ID, &booking.CustomerID, &booking.RideID, &booking.PickupLocation,
			&booking.DropoffLocation, &booking.PickupLatitude, &booking.PickupLongitude,
			&booking.DropoffLatitude, &booking.DropoffLongitude, &booking.Status,
			&booking.Fare, &booking.Distance, &booking.CreatedAt, &booking.UpdatedAt,
		)
		if err != nil {
			http.Error(w, "Failed to scan bookings: "+err.Error(), http.StatusInternalServerError)
			return
		}
		bookings = append(bookings, booking)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) GetRiderBookings(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	riderID := vars["riderId"]

	rows, err := h.db.Query(
		`SELECT b.id, b.customer_id, b.ride_id, b.pickup_location, b.dropoff_location, 
		 b.pickup_latitude, b.pickup_longitude, b.dropoff_latitude, b.dropoff_longitude, 
		 b.status, b.fare, b.distance, b.created_at, b.updated_at 
		 FROM bookings b
		 JOIN rides r ON b.ride_id = r.id
		 WHERE r.rider_id = $1 ORDER BY b.created_at DESC`,
		riderID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch bookings: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var bookings []Booking
	for rows.Next() {
		var booking Booking
		err := rows.Scan(
			&booking.ID, &booking.CustomerID, &booking.RideID, &booking.PickupLocation,
			&booking.DropoffLocation, &booking.PickupLatitude, &booking.PickupLongitude,
			&booking.DropoffLatitude, &booking.DropoffLongitude, &booking.Status,
			&booking.Fare, &booking.Distance, &booking.CreatedAt, &booking.UpdatedAt,
		)
		if err != nil {
			http.Error(w, "Failed to scan bookings: "+err.Error(), http.StatusInternalServerError)
			return
		}
		bookings = append(bookings, booking)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) GetBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var booking Booking
	err := h.db.QueryRow(
		`SELECT id, customer_id, ride_id, pickup_location, dropoff_location, 
		 pickup_latitude, pickup_longitude, dropoff_latitude, dropoff_longitude, 
		 status, fare, distance, created_at, updated_at 
		 FROM bookings WHERE id = $1`,
		id,
	).Scan(&booking.ID, &booking.CustomerID, &booking.RideID, &booking.PickupLocation,
		&booking.DropoffLocation, &booking.PickupLatitude, &booking.PickupLongitude,
		&booking.DropoffLatitude, &booking.DropoffLongitude, &booking.Status,
		&booking.Fare, &booking.Distance, &booking.CreatedAt, &booking.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Booking not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(booking)
}

func (h *BookingHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Get booking to find ride_id
	var rideID uuid.UUID
	err := h.db.QueryRow(
		`SELECT ride_id FROM bookings WHERE id = $1`,
		id,
	).Scan(&rideID)

	if err == sql.ErrNoRows {
		http.Error(w, "Booking not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Update booking status
	_, err = h.db.Exec(
		`UPDATE bookings SET status = 'cancelled', updated_at = $1 WHERE id = $2`,
		time.Now(), id,
	)
	if err != nil {
		http.Error(w, "Failed to cancel booking: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Update ride status back to available
	_, err = h.db.Exec(
		`UPDATE rides SET status = 'available', updated_at = $1 WHERE id = $2`,
		time.Now(), rideID,
	)
	if err != nil {
		http.Error(w, "Failed to update ride status: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
}

// calculateDistance calculates the distance between two coordinates using Haversine formula
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth radius in kilometers
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
