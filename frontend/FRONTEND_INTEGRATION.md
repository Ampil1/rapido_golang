# Frontend Integration Guide - How It Works with Backend

## 📋 Table of Contents
1. [Architecture Overview](#architecture-overview)
2. [API Service Layer](#api-service-layer)
3. [Page Components](#page-components)
4. [Routing & Navigation](#routing--navigation)
5. [Data Flow Examples](#data-flow-examples)
6. [State Management](#state-management)

---

## 🏗️ Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (React)                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Pages      │  │  Components  │  │   Services   │     │
│  │  (UI/Forms)  │→ │   (Navbar)   │  │   (API.js)   │     │
│  └──────┬───────┘  └──────────────┘  └──────┬───────┘     │
│         │                                    │              │
│         └────────────────┬───────────────────┘              │
│                          │                                   │
│                          ↓ HTTP Requests                     │
└──────────────────────────┼───────────────────────────────────┘
                           │
                           │ http://localhost:8080/api
                           │
┌──────────────────────────┼───────────────────────────────────┐
│                    Backend (Go)                              │
│                          │                                   │
│         ┌────────────────┴────────────────┐                 │
│         │                                 │                  │
│    ┌────▼────┐                      ┌────▼────┐            │
│    │ Router  │                      │ Handlers│            │
│    │ (Mux)   │                      │         │            │
│    └────┬────┘                      └────┬────┘            │
│         │                                 │                  │
│         └────────────────┬────────────────┘                 │
│                          │                                   │
│                          ↓                                   │
│                    ┌──────────┐                             │
│                    │Database  │                             │
│                    │PostgreSQL│                             │
│                    └──────────┘                             │
└─────────────────────────────────────────────────────────────┘
```

---

## 🔌 API Service Layer

### Location: `src/services/api.js`

**Purpose:** Centralized API client that handles all backend communication.

### How It Works:

```javascript
// 1. Create axios instance with base URL
const api = axios.create({
  baseURL: 'http://localhost:8080/api',  // Backend API base
  headers: {
    'Content-Type': 'application/json',
  },
});

// 2. Export organized API functions
export const customerAPI = {
  register: (data) => api.post('/customers/register', data),
  login: (data) => api.post('/customers/login', data),
  getCustomer: (id) => api.get(`/customers/${id}`),
};
```

### API Modules:

1. **customerAPI** - Customer operations
   - `register(data)` → `POST /api/customers/register`
   - `login(data)` → `POST /api/customers/login`
   - `getCustomer(id)` → `GET /api/customers/{id}`

2. **riderAPI** - Rider operations
   - `register(data)` → `POST /api/riders/register`
   - `login(data)` → `POST /api/riders/login`
   - `activateRide(id, data)` → `POST /api/riders/{id}/activate`
   - `deactivateRide(id)` → `POST /api/riders/{id}/deactivate`

3. **rideAPI** - Ride operations
   - `getAvailableRides()` → `GET /api/rides`
   - `getRide(id)` → `GET /api/rides/{id}`

4. **bookingAPI** - Booking operations
   - `createBooking(data)` → `POST /api/bookings`
   - `getCustomerBookings(customerId)` → `GET /api/bookings/customer/{customerId}`
   - `getRiderBookings(riderId)` → `GET /api/bookings/rider/{riderId}`
   - `cancelBooking(id)` → `POST /api/bookings/{id}/cancel`

---

## 📄 Page Components

### Location: `src/pages/`

Each page component:
1. **Imports API functions** from `services/api.js`
2. **Manages local state** (form data, loading, errors)
3. **Calls API** on user actions (form submit, button click)
4. **Handles responses** (success → navigate, error → show message)

### Example: Customer Registration Flow

**File:** `src/pages/CustomerRegister.js`

```javascript
// 1. Import API service
import { customerAPI } from '../services/api';

// 2. Component state
const [formData, setFormData] = useState({
  name: '', email: '', phone: '', password: ''
});

// 3. Handle form submission
const handleSubmit = async (e) => {
  e.preventDefault();
  
  try {
    // 4. Call backend API
    const response = await customerAPI.register(formData);
    
    // 5. Handle success
    localStorage.setItem('userId', response.data.id);
    localStorage.setItem('userName', response.data.name);
    navigate('/customer/dashboard');
  } catch (err) {
    // 6. Handle error
    setError(err.response?.data?.error || 'Registration failed');
  }
};
```

### Page Structure:

```
src/pages/
├── CustomerRegister.js    → Uses customerAPI.register()
├── CustomerLogin.js        → Uses customerAPI.login()
├── CustomerDashboard.js   → Uses bookingAPI, rideAPI
├── RiderRegister.js       → Uses riderAPI.register()
├── RiderLogin.js          → Uses riderAPI.login()
└── RiderDashboard.js      → Uses riderAPI, bookingAPI
```

---

## 🧭 Routing & Navigation

### Location: `src/App.js`

**React Router** handles navigation between pages:

```javascript
<Routes>
  <Route path="/customer/register" element={<CustomerRegister />} />
  <Route path="/customer/login" element={<CustomerLogin />} />
  <Route path="/customer/dashboard" element={<CustomerDashboard />} />
  <Route path="/rider/register" element={<RiderRegister />} />
  <Route path="/rider/login" element={<RiderLogin />} />
  <Route path="/rider/dashboard" element={<RiderDashboard />} />
</Routes>
```

### Navigation Flow:

```
User visits → App.js routes → Page Component → User action → API call → Backend → Response → Update UI/Navigate
```

---

## 🔄 Data Flow Examples

### Example 1: Customer Registration

```
1. User fills form (CustomerRegister.js)
   ↓
2. User clicks "Register" button
   ↓
3. handleSubmit() called
   ↓
4. customerAPI.register(formData) called
   ↓
5. axios sends POST http://localhost:8080/api/customers/register
   ↓
6. Backend receives request (customer_handler.go)
   ↓
7. Backend validates, hashes password, inserts into DB
   ↓
8. Backend returns Customer object (JSON)
   ↓
9. Frontend receives response
   ↓
10. Success: Save userId to localStorage, navigate to dashboard
    Error: Show error message
```

### Example 2: Booking a Ride

```
1. CustomerDashboard loads
   ↓
2. useEffect() calls:
   - rideAPI.getAvailableRides() → GET /api/rides
   - bookingAPI.getCustomerBookings() → GET /api/bookings/customer/{id}
   ↓
3. User fills booking form (pickup, dropoff)
   ↓
4. User clicks "Book Ride"
   ↓
5. bookingAPI.createBooking(payload) → POST /api/bookings
   ↓
6. Backend finds available ride, creates booking
   ↓
7. Backend returns Booking object
   ↓
8. Frontend refreshes bookings list, shows success message
```

### Example 3: Rider Activating Ride

```
1. RiderDashboard loads
   ↓
2. Rider enters location (latitude, longitude)
   ↓
3. Rider clicks "Activate Ride"
   ↓
4. riderAPI.activateRide(riderId, {latitude, longitude})
   ↓
5. POST /api/riders/{id}/activate
   ↓
6. Backend updates rider.is_active=true, creates ride entry
   ↓
7. Frontend updates UI to show "Active" status
```

---

## 💾 State Management

### Local Storage (Simple Auth)

**Location:** Used in all pages/components

```javascript
// After successful login/register
localStorage.setItem('userId', response.data.id);
localStorage.setItem('userName', response.data.name);
localStorage.setItem('userType', 'customer' | 'rider');

// Check if logged in
const userId = localStorage.getItem('userId');
if (!userId) {
  navigate('/customer/login');
}

// Logout
localStorage.removeItem('userId');
localStorage.removeItem('userType');
localStorage.removeItem('userName');
```

### Component State (React Hooks)

**Each page manages its own state:**

```javascript
// Form data
const [formData, setFormData] = useState({...});

// Loading state
const [loading, setLoading] = useState(false);

// Error messages
const [error, setError] = useState('');

// Data from API
const [bookings, setBookings] = useState([]);
const [availableRides, setAvailableRides] = useState([]);
```

---

## 🔗 Integration Points

### 1. API Base URL Configuration

**File:** `src/services/api.js`

```javascript
const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';
```

**To change backend URL:**
- Create `.env` in `frontend/`:
  ```
  REACT_APP_API_URL=http://your-backend-url/api
  ```

### 2. Proxy Configuration (Development)

**File:** `package.json`

```json
{
  "proxy": "http://localhost:8080"
}
```

This allows React dev server to proxy API requests, avoiding CORS issues in development.

### 3. CORS Headers (Backend)

**File:** `backend/main.go`

```go
w.Header().Set("Access-Control-Allow-Origin", "*")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
```

---

## 📝 Complete Request Flow

### Step-by-Step: Customer Books a Ride

```
┌─────────────────────────────────────────────────────────────┐
│ FRONTEND: CustomerDashboard.js                              │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ 1. User fills form & clicks "Book Ride"
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ handleBookRide() function                                  │
│ - Validates form data                                      │
│ - Creates bookingPayload object                            │
│ - Calls bookingAPI.createBooking(payload)                  │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ 2. axios.post('/bookings', payload)
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ API SERVICE: src/services/api.js                            │
│ bookingAPI.createBooking(data)                             │
│ → api.post('/bookings', data)                              │
│ → Full URL: http://localhost:8080/api/bookings             │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ 3. HTTP POST Request
                          │    Headers: Content-Type: application/json
                          │    Body: {customer_id, pickup_location, ...}
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ BACKEND: main.go                                           │
│ - CORS middleware adds headers                            │
│ - Router matches /api/bookings → bookingHandler.CreateBooking
└─────────────────────────────────────────────────────────────┘
                          │
                          │ 4. Handler processes request
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ BACKEND: booking_handler.go                                │
│ CreateBooking() function:                                  │
│ - Decodes JSON body                                        │
│ - Validates input                                         │
│ - Finds available ride (SQL query)                         │
│ - Calculates fare & distance                               │
│ - Inserts booking into database                            │
│ - Updates ride status to 'booked'                         │
│ - Returns Booking object (JSON)                            │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ 5. HTTP Response
                          │    Status: 201 Created
                          │    Body: {id, customer_id, ride_id, ...}
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ FRONTEND: CustomerDashboard.js                             │
│ - Receives response                                        │
│ - Shows success message                                    │
│ - Refreshes bookings list (loadBookings())                 │
│ - Refreshes available rides (loadAvailableRides())         │
│ - Clears form                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 🎯 Key Integration Points Summary

| Frontend File | Backend Endpoint | Purpose |
|--------------|------------------|---------|
| `CustomerRegister.js` | `POST /api/customers/register` | Register new customer |
| `CustomerLogin.js` | `POST /api/customers/login` | Customer authentication |
| `CustomerDashboard.js` | `GET /api/rides` | List available rides |
| `CustomerDashboard.js` | `POST /api/bookings` | Create booking |
| `CustomerDashboard.js` | `GET /api/bookings/customer/{id}` | Get customer bookings |
| `RiderRegister.js` | `POST /api/riders/register` | Register new rider |
| `RiderLogin.js` | `POST /api/riders/login` | Rider authentication |
| `RiderDashboard.js` | `POST /api/riders/{id}/activate` | Activate ride |
| `RiderDashboard.js` | `GET /api/bookings/rider/{id}` | Get rider bookings |

---

## 🐛 Debugging Tips

### Check API Calls in Browser:

1. **Open DevTools** (F12)
2. **Network Tab** → Filter by "XHR"
3. **Click on request** → See:
   - Request URL
   - Request Headers
   - Request Payload
   - Response Status
   - Response Data

### Common Issues:

1. **CORS Error** → Backend CORS middleware not working
2. **404 Not Found** → Wrong API endpoint URL
3. **500 Error** → Backend error (check backend logs)
4. **Network Error** → Backend server not running

### Check Backend Logs:

```bash
cd backend
go run .
# Watch for:
# - "Server starting on port 8080"
# - Database connection messages
# - Request logs (if added)
```

---

## 📚 File Structure Reference

```
frontend/
├── src/
│   ├── services/
│   │   └── api.js              ← API client (all backend calls)
│   ├── pages/
│   │   ├── CustomerRegister.js ← Uses customerAPI.register()
│   │   ├── CustomerLogin.js    ← Uses customerAPI.login()
│   │   ├── CustomerDashboard.js ← Uses bookingAPI, rideAPI
│   │   ├── RiderRegister.js    ← Uses riderAPI.register()
│   │   ├── RiderLogin.js       ← Uses riderAPI.login()
│   │   └── RiderDashboard.js   ← Uses riderAPI, bookingAPI
│   ├── components/
│   │   └── Navbar.js           ← Navigation, logout
│   └── App.js                  ← Router configuration
└── package.json                ← Proxy config for dev server
```

---

This architecture keeps frontend and backend **decoupled** - the frontend only knows about API endpoints, not database or backend internals.
