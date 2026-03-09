package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type RideHandler struct {
	db *sql.DB
}

func NewRideHandler(db *sql.DB) *RideHandler {
	return &RideHandler{db: db}
}

func (h *RideHandler) GetAvailableRides(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT r.id, r.rider_id, r.status, r.created_at, r.updated_at,
			rd.name, rd.vehicle_type, rd.vehicle_number, rd.current_latitude, rd.current_longitude
		 FROM rides r
		 JOIN riders rd ON r.rider_id = rd.id
		 WHERE r.status = 'available' AND rd.is_active = TRUE`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch rides: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type RideWithRider struct {
		Ride
		RiderName        string   `json:"rider_name"`
		VehicleType      string   `json:"vehicle_type"`
		VehicleNumber    string   `json:"vehicle_number"`
		CurrentLatitude  *float64 `json:"current_latitude,omitempty"`
		CurrentLongitude *float64 `json:"current_longitude,omitempty"`
	}

	var rides []RideWithRider
	for rows.Next() {
		var ride RideWithRider
		err := rows.Scan(
			&ride.ID, &ride.RiderID, &ride.Status, &ride.CreatedAt, &ride.UpdatedAt,
			&ride.RiderName, &ride.VehicleType, &ride.VehicleNumber,
			&ride.CurrentLatitude, &ride.CurrentLongitude,
		)
		if err != nil {
			http.Error(w, "Failed to scan rides: "+err.Error(), http.StatusInternalServerError)
			return
		}
		rides = append(rides, ride)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rides)
}

func (h *RideHandler) GetRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var ride Ride
	err := h.db.QueryRow(
		`SELECT id, rider_id, status, created_at, updated_at 
		 FROM rides WHERE id = $1`,
		id,
	).Scan(&ride.ID, &ride.RiderID, &ride.Status, &ride.CreatedAt, &ride.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Ride not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ride)
}
