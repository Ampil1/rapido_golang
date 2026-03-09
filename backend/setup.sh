#!/bin/bash

echo "Setting up Rapido Backend..."

# Check if .env exists
if [ ! -f .env ]; then
    echo "Creating .env file from .env.example..."
    cp .env.example .env
    echo "Please update .env with your database credentials"
fi

# Download Go dependencies
echo "Downloading Go dependencies..."
go mod download

echo "Backend setup complete!"
echo "Make sure PostgreSQL is running and update .env with your database credentials"
echo "Then run: go run ."
