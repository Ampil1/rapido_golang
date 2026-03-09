package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	db, err := InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize router
	r := mux.NewRouter()

	// CORS middleware - must be applied before routes
	r.Use(corsMiddleware)

	// Initialize handlers
	customerHandler := NewCustomerHandler(db)
	riderHandler := NewRiderHandler(db)
	rideHandler := NewRideHandler(db)
	bookingHandler := NewBookingHandler(db)

	// Customer routes
	r.HandleFunc("/api/customers/register", customerHandler.Register).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/customers/login", customerHandler.Login).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/customers/{id}", customerHandler.GetCustomer).Methods("GET", "OPTIONS")

	// Rider routes
	r.HandleFunc("/api/riders/register", riderHandler.Register).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/riders/login", riderHandler.Login).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/riders/{id}", riderHandler.GetRider).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/riders/{id}/activate", riderHandler.ActivateRide).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/riders/{id}/deactivate", riderHandler.DeactivateRide).Methods("POST", "OPTIONS")

	// Ride routes
	r.HandleFunc("/api/rides", rideHandler.GetAvailableRides).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/rides/{id}", rideHandler.GetRide).Methods("GET", "OPTIONS")

	// Booking routes
	r.HandleFunc("/api/bookings", bookingHandler.CreateBooking).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/bookings/customer/{customerId}", bookingHandler.GetCustomerBookings).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/bookings/rider/{riderId}", bookingHandler.GetRiderBookings).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/bookings/{id}", bookingHandler.GetBooking).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/bookings/{id}/cancel", bookingHandler.CancelBooking).Methods("POST", "OPTIONS")

	// Swagger UI and OpenAPI spec (no /api prefix)
	r.PathPrefix("/swagger/").Handler(swaggerHandler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
