# Rapido App - Ride Booking Application

A full-stack ride-sharing application built with Go (backend) and React (frontend), using PostgreSQL as the database.

## Features

### Customer Features
- Customer registration and login
- Book rides from place A to place B
- View available rides
- View booking history
- Cancel bookings

### Rider Features
- Rider registration and login
- Onboard with vehicle details (type, number, license)
- Activate/deactivate rides
- View booking requests
- Track ride status

## Tech Stack

- **Backend**: Go (Golang)
- **Frontend**: React
- **Database**: PostgreSQL
- **API**: RESTful API with Gorilla Mux

## Project Structure

```
RAPIDO_APP/
├── backend/
│   ├── main.go              # Main server file
│   ├── database.go          # Database connection and schema
│   ├── models.go             # Data models
│   ├── auth.go               # Authentication utilities
│   ├── customer_handler.go   # Customer API handlers
│   ├── rider_handler.go      # Rider API handlers
│   ├── ride_handler.go       # Ride API handlers
│   ├── booking_handler.go    # Booking API handlers
│   ├── go.mod                # Go dependencies
│   └── .env.example          # Environment variables example
├── frontend/
│   ├── src/
│   │   ├── components/       # React components
│   │   ├── pages/            # Page components
│   │   ├── services/         # API service functions
│   │   ├── App.js            # Main App component
│   │   └── index.js          # Entry point
│   ├── public/
│   └── package.json          # Node dependencies
└── README.md
```

## Setup Instructions

### Prerequisites

- Go 1.21 or higher
- Node.js 16+ and npm
- PostgreSQL 12+

### Database Setup (do this first, once)

PostgreSQL requires the **database to exist** before the Go app can connect. The app then creates the **tables** automatically.

1. Create the database (one time only):

   **Option A – Docker (same as team-shop-plus, no psql needed):**
   ```bash
   # From project root (RAPIDO_APP)
   docker compose up -d postgres
   ```
   The `postgres` image creates `rapido_db` automatically (`POSTGRES_DB=rapido_db`). Your `backend/.env` (DB_HOST=localhost, DB_PORT=5432, DB_USER=postgres, DB_PASSWORD=root, DB_NAME=rapido_db) works as-is.

   **Option B – script (from `backend/`):**
   ```bash
   chmod +x scripts/create_db.sh
   ./scripts/create_db.sh
   ```

   **Option C – manually (PgAdmin or psql):**
   In PgAdmin: right‑click **Databases** → Create → Database → name `rapido_db`, owner `postgres`.  
   Or: `psql -U postgres -h localhost -c "CREATE DATABASE rapido_db;"`

2. Update the `.env` file in the backend directory (Docker Option A uses these already):
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=rapido_db
PORT=8080
```

### Backend Setup

1. Navigate to the backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Copy `.env.example` to `.env` and update with your database credentials

4. Run the server:
```bash
go run .
```

The backend server will start on `http://localhost:8080`.

**Auto-restart on file changes (development):** install [Air](https://github.com/air-verse/air) and run from `backend/`:
```bash
go install github.com/air-verse/air@latest
air
```
The app will rebuild and restart when you change any `.go` or `openapi.yaml` file.

### Frontend Setup

1. Navigate to the frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create a `.env` file (optional, defaults to localhost:8080):
```env
REACT_APP_API_URL=http://localhost:8080/api
```

4. Start the development server:
```bash
npm start
```

The frontend will start on `http://localhost:3000`

## Swagger (API docs)

With the backend running, open in a browser:

- **Swagger UI:** [http://localhost:8080/swagger/](http://localhost:8080/swagger/)
- **OpenAPI spec:** [http://localhost:8080/swagger/openapi.yaml](http://localhost:8080/swagger/openapi.yaml)

All API modules (Customers, Riders, Rides, Bookings) are documented and try-it-out is available.

## API Endpoints

### Customer Endpoints
- `POST /api/customers/register` - Register a new customer
- `POST /api/customers/login` - Customer login
- `GET /api/customers/{id}` - Get customer details

### Rider Endpoints
- `POST /api/riders/register` - Register a new rider
- `POST /api/riders/login` - Rider login
- `GET /api/riders/{id}` - Get rider details
- `POST /api/riders/{id}/activate` - Activate ride
- `POST /api/riders/{id}/deactivate` - Deactivate ride

### Ride Endpoints
- `GET /api/rides` - Get available rides
- `GET /api/rides/{id}` - Get ride details

### Booking Endpoints
- `POST /api/bookings` - Create a new booking
- `GET /api/bookings/customer/{customerId}` - Get customer bookings
- `GET /api/bookings/rider/{riderId}` - Get rider bookings
- `GET /api/bookings/{id}` - Get booking details
- `POST /api/bookings/{id}/cancel` - Cancel a booking

## Usage

1. **For Customers:**
   - Register/Login as a customer
   - Navigate to dashboard
   - Enter pickup and dropoff locations
   - Book a ride
   - View and manage bookings

2. **For Riders:**
   - Register/Login as a rider (provide vehicle details)
   - Navigate to dashboard
   - Enter your current location
   - Activate your ride to start accepting bookings
   - View incoming booking requests

## Database Schema

- **customers**: Customer information
- **riders**: Rider information with vehicle details
- **rides**: Active rides created by riders
- **bookings**: Ride bookings made by customers

## Development

The application uses:
- CORS enabled for frontend-backend communication
- Password hashing with bcrypt
- UUID for primary keys
- Timestamps for tracking creation/updates

## License

MIT License
