package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type RiderHandler struct {
	db *sql.DB
}

func NewRiderHandler(db *sql.DB) *RiderHandler {
	return &RiderHandler{db: db}
}

func (h *RiderHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RiderRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.Name == "" || req.Email == "" || req.Phone == "" || req.Password == "" ||
		req.VehicleType == "" || req.VehicleNumber == "" || req.LicenseNumber == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	// Hash password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Insert rider
	var rider Rider
	err = h.db.QueryRow(
		`INSERT INTO riders (name, email, phone, password_hash, vehicle_type, vehicle_number, license_number) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7) 
		 RETURNING id, name, email, phone, vehicle_type, vehicle_number, license_number, is_active, created_at`,
		req.Name, req.Email, req.Phone, hashedPassword, req.VehicleType, req.VehicleNumber, req.LicenseNumber,
	).Scan(&rider.ID, &rider.Name, &rider.Email, &rider.Phone, &rider.VehicleType, &rider.VehicleNumber, 
		&rider.LicenseNumber, &rider.IsActive, &rider.CreatedAt)

	if err != nil {
		http.Error(w, "Failed to register rider: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rider)
}

func (h *RiderHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var rider Rider
	err := h.db.QueryRow(
		`SELECT id, name, email, phone, password_hash, vehicle_type, vehicle_number, 
		 license_number, is_active, current_latitude, current_longitude, created_at 
		 FROM riders WHERE email = $1`,
		req.Email,
	).Scan(&rider.ID, &rider.Name, &rider.Email, &rider.Phone, &rider.PasswordHash, 
		&rider.VehicleType, &rider.VehicleNumber, &rider.LicenseNumber, &rider.IsActive,
		&rider.CurrentLatitude, &rider.CurrentLongitude, &rider.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !checkPasswordHash(req.Password, rider.PasswordHash) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Don't send password hash
	rider.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rider)
}

func (h *RiderHandler) GetRider(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var rider Rider
	err := h.db.QueryRow(
		`SELECT id, name, email, phone, vehicle_type, vehicle_number, license_number, 
		 is_active, current_latitude, current_longitude, created_at 
		 FROM riders WHERE id = $1`,
		id,
	).Scan(&rider.ID, &rider.Name, &rider.Email, &rider.Phone, &rider.VehicleType, 
		&rider.VehicleNumber, &rider.LicenseNumber, &rider.IsActive, 
		&rider.CurrentLatitude, &rider.CurrentLongitude, &rider.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Rider not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rider)
}

func (h *RiderHandler) ActivateRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	riderID := vars["id"]

	var req ActivateRideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update rider status to active and location
	_, err := h.db.Exec(
		`UPDATE riders SET is_active = TRUE, current_latitude = $1, current_longitude = $2 
		 WHERE id = $3`,
		req.Latitude, req.Longitude, riderID,
	)
	if err != nil {
		http.Error(w, "Failed to activate ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Create a ride entry
	var ride Ride
	err = h.db.QueryRow(
		`INSERT INTO rides (rider_id, status) 
		 VALUES ($1, 'available') 
		 RETURNING id, rider_id, status, created_at, updated_at`,
		riderID,
	).Scan(&ride.ID, &ride.RiderID, &ride.Status, &ride.CreatedAt, &ride.UpdatedAt)

	if err != nil {
		http.Error(w, "Failed to create ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ride)
}

func (h *RiderHandler) DeactivateRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	riderID := vars["id"]

	// Update rider status to inactive
	_, err := h.db.Exec(
		`UPDATE riders SET is_active = FALSE WHERE id = $1`,
		riderID,
	)
	if err != nil {
		http.Error(w, "Failed to deactivate ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Update all active rides for this rider
	_, err = h.db.Exec(
		`UPDATE rides SET status = 'cancelled', updated_at = $1 
		 WHERE rider_id = $2 AND status = 'available'`,
		time.Now(), riderID,
	)
	if err != nil {
		http.Error(w, "Failed to update rides: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Ride deactivated successfully"})
}
