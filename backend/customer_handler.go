package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type CustomerHandler struct {
	db *sql.DB
}

func NewCustomerHandler(db *sql.DB) *CustomerHandler {
	return &CustomerHandler{db: db}
}

func (h *CustomerHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.Name == "" || req.Email == "" || req.Phone == "" || req.Password == "" {
		sendJSONError(w, "All fields are required", http.StatusBadRequest)
		return
	}

	// Hash password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		sendJSONError(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Insert customer
	var customer Customer
	err = h.db.QueryRow(
		`INSERT INTO customers (name, email, phone, password_hash) 
		 VALUES ($1, $2, $3, $4) 
		 RETURNING id, name, email, phone, created_at`,
		req.Name, req.Email, req.Phone, hashedPassword,
	).Scan(&customer.ID, &customer.Name, &customer.Email, &customer.Phone, &customer.CreatedAt)

	if err != nil {
		// Check for duplicate email or phone
		if err.Error() != "" {
			sendJSONError(w, "Registration failed: "+err.Error(), http.StatusBadRequest)
		} else {
			sendJSONError(w, "Failed to register customer", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}

func (h *CustomerHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var customer Customer
	err := h.db.QueryRow(
		`SELECT id, name, email, phone, password_hash, created_at 
		 FROM customers WHERE email = $1`,
		req.Email,
	).Scan(&customer.ID, &customer.Name, &customer.Email, &customer.Phone, &customer.PasswordHash, &customer.CreatedAt)

	if err == sql.ErrNoRows {
		sendJSONError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		sendJSONError(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !checkPasswordHash(req.Password, customer.PasswordHash) {
		sendJSONError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Don't send password hash
	customer.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}

func (h *CustomerHandler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var customer Customer
	err := h.db.QueryRow(
		`SELECT id, name, email, phone, created_at 
		 FROM customers WHERE id = $1`,
		id,
	).Scan(&customer.ID, &customer.Name, &customer.Email, &customer.Phone, &customer.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}
