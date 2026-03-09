import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Customer APIs
export const customerAPI = {
  register: (data) => api.post('/customers/register', data),
  login: (data) => api.post('/customers/login', data),
  getCustomer: (id) => api.get(`/customers/${id}`),
};

// Rider APIs
export const riderAPI = {
  register: (data) => api.post('/riders/register', data),
  login: (data) => api.post('/riders/login', data),
  getRider: (id) => api.get(`/riders/${id}`),
  activateRide: (id, data) => api.post(`/riders/${id}/activate`, data),
  deactivateRide: (id) => api.post(`/riders/${id}/deactivate`),
};

// Ride APIs
export const rideAPI = {
  getAvailableRides: () => api.get('/rides'),
  getRide: (id) => api.get(`/rides/${id}`),
};

// Booking APIs
export const bookingAPI = {
  createBooking: (data) => api.post('/bookings', data),
  getCustomerBookings: (customerId) => api.get(`/bookings/customer/${customerId}`),
  getRiderBookings: (riderId) => api.get(`/bookings/rider/${riderId}`),
  getBooking: (id) => api.get(`/bookings/${id}`),
  cancelBooking: (id) => api.post(`/bookings/${id}/cancel`),
};

export default api;
