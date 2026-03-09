package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

func InitDB() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}

	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}

	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "postgres"
	}

	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "rapido_db"
	}

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		// If database does not exist, create it and reconnect
		if strings.Contains(err.Error(), "does not exist") {
			db.Close()
			psqlDefault := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
				host, port, user, password)
			admin, openErr := sql.Open("postgres", psqlDefault)
			if openErr != nil {
				return nil, fmt.Errorf("failed to connect to postgres: %v", openErr)
			}
			defer admin.Close()
			if _, execErr := admin.Exec(fmt.Sprintf("CREATE DATABASE %s", dbname)); execErr != nil {
				return nil, fmt.Errorf("failed to create database %s: %v", dbname, execErr)
			}
			log.Printf("Created database %s", dbname)
			db, err = sql.Open("postgres", psqlInfo)
			if err != nil {
				return nil, err
			}
			if err = db.Ping(); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	log.Println("Successfully connected to database")

	// Create tables
	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS customers (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			phone VARCHAR(20) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS riders (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			phone VARCHAR(20) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			vehicle_type VARCHAR(50) NOT NULL,
			vehicle_number VARCHAR(50) NOT NULL,
			license_number VARCHAR(100) NOT NULL,
			is_active BOOLEAN DEFAULT FALSE,
			current_latitude DECIMAL(10, 8),
			current_longitude DECIMAL(11, 8),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS rides (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			rider_id UUID NOT NULL REFERENCES riders(id) ON DELETE CASCADE,
			status VARCHAR(20) DEFAULT 'available',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS bookings (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
			ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
			pickup_location VARCHAR(255) NOT NULL,
			dropoff_location VARCHAR(255) NOT NULL,
			pickup_latitude DECIMAL(10, 8),
			pickup_longitude DECIMAL(11, 8),
			dropoff_latitude DECIMAL(10, 8),
			dropoff_longitude DECIMAL(11, 8),
			status VARCHAR(20) DEFAULT 'pending',
			fare DECIMAL(10, 2),
			distance DECIMAL(10, 2),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE INDEX IF NOT EXISTS idx_riders_is_active ON riders(is_active)`,
		`CREATE INDEX IF NOT EXISTS idx_rides_status ON rides(status)`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_customer_id ON bookings(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_ride_id ON bookings(ride_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("error creating table: %v", err)
		}
	}

	log.Println("Database tables created successfully")
	return nil
}
