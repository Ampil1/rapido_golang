import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { bookingAPI, rideAPI } from '../services/api';
import './Dashboard.css';

function CustomerDashboard() {
  const navigate = useNavigate();
  const customerId = localStorage.getItem('userId');
  const [bookings, setBookings] = useState([]);
  const [availableRides, setAvailableRides] = useState([]);
  const [showBookingForm, setShowBookingForm] = useState(false);
  const [bookingData, setBookingData] = useState({
    pickup_location: '',
    dropoff_location: '',
    pickup_latitude: '',
    pickup_longitude: '',
    dropoff_latitude: '',
    dropoff_longitude: '',
  });
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    if (!customerId) {
      navigate('/customer/login');
      return;
    }
    loadBookings();
    loadAvailableRides();
  }, [customerId, navigate]);

  const loadBookings = async () => {
    try {
      const response = await bookingAPI.getCustomerBookings(customerId);
      setBookings(response.data);
    } catch (err) {
      console.error('Failed to load bookings:', err);
    }
  };

  const loadAvailableRides = async () => {
    try {
      const response = await rideAPI.getAvailableRides();
      setAvailableRides(response.data);
    } catch (err) {
      console.error('Failed to load rides:', err);
    }
  };

  const handleBookingChange = (e) => {
    setBookingData({
      ...bookingData,
      [e.target.name]: e.target.value,
    });
  };

  const handleBookRide = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');

    if (!bookingData.pickup_location || !bookingData.dropoff_location) {
      setError('Please provide both pickup and dropoff locations');
      return;
    }

    try {
      const bookingPayload = {
        customer_id: customerId,
        pickup_location: bookingData.pickup_location,
        dropoff_location: bookingData.dropoff_location,
      };

      if (bookingData.pickup_latitude && bookingData.pickup_longitude) {
        bookingPayload.pickup_latitude = parseFloat(bookingData.pickup_latitude);
        bookingPayload.pickup_longitude = parseFloat(bookingData.pickup_longitude);
      }

      if (bookingData.dropoff_latitude && bookingData.dropoff_longitude) {
        bookingPayload.dropoff_latitude = parseFloat(bookingData.dropoff_latitude);
        bookingPayload.dropoff_longitude = parseFloat(bookingData.dropoff_longitude);
      }

      await bookingAPI.createBooking(bookingPayload);
      setSuccess('Ride booked successfully!');
      setShowBookingForm(false);
      setBookingData({
        pickup_location: '',
        dropoff_location: '',
        pickup_latitude: '',
        pickup_longitude: '',
        dropoff_latitude: '',
        dropoff_longitude: '',
      });
      loadBookings();
      loadAvailableRides();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to book ride. Please try again.');
    }
  };

  const handleCancelBooking = async (bookingId) => {
    if (window.confirm('Are you sure you want to cancel this booking?')) {
      try {
        await bookingAPI.cancelBooking(bookingId);
        setSuccess('Booking cancelled successfully!');
        loadBookings();
        loadAvailableRides();
      } catch (err) {
        setError('Failed to cancel booking. Please try again.');
      }
    }
  };

  return (
    <div className="container">
      <h1>Customer Dashboard</h1>

      {error && <div className="error-message">{error}</div>}
      {success && <div className="success-message">{success}</div>}

      <div className="dashboard-section">
        <div className="section-header">
          <h2>Book a Ride</h2>
          <button
            className="btn btn-primary"
            onClick={() => setShowBookingForm(!showBookingForm)}
          >
            {showBookingForm ? 'Cancel' : 'New Booking'}
          </button>
        </div>

        {showBookingForm && (
          <div className="card">
            <form onSubmit={handleBookRide}>
              <div className="form-group">
                <label>Pickup Location</label>
                <input
                  type="text"
                  name="pickup_location"
                  value={bookingData.pickup_location}
                  onChange={handleBookingChange}
                  placeholder="e.g., Central Park, New York"
                  required
                />
              </div>
              <div className="form-group">
                <label>Dropoff Location</label>
                <input
                  type="text"
                  name="dropoff_location"
                  value={bookingData.dropoff_location}
                  onChange={handleBookingChange}
                  placeholder="e.g., Times Square, New York"
                  required
                />
              </div>
              <div className="form-row">
                <div className="form-group">
                  <label>Pickup Latitude (Optional)</label>
                  <input
                    type="number"
                    step="any"
                    name="pickup_latitude"
                    value={bookingData.pickup_latitude}
                    onChange={handleBookingChange}
                    placeholder="e.g., 40.785091"
                  />
                </div>
                <div className="form-group">
                  <label>Pickup Longitude (Optional)</label>
                  <input
                    type="number"
                    step="any"
                    name="pickup_longitude"
                    value={bookingData.pickup_longitude}
                    onChange={handleBookingChange}
                    placeholder="e.g., -73.968285"
                  />
                </div>
              </div>
              <div className="form-row">
                <div className="form-group">
                  <label>Dropoff Latitude (Optional)</label>
                  <input
                    type="number"
                    step="any"
                    name="dropoff_latitude"
                    value={bookingData.dropoff_latitude}
                    onChange={handleBookingChange}
                    placeholder="e.g., 40.758896"
                  />
                </div>
                <div className="form-group">
                  <label>Dropoff Longitude (Optional)</label>
                  <input
                    type="number"
                    step="any"
                    name="dropoff_longitude"
                    value={bookingData.dropoff_longitude}
                    onChange={handleBookingChange}
                    placeholder="e.g., -73.985130"
                  />
                </div>
              </div>
              <button type="submit" className="btn btn-primary">
                Book Ride
              </button>
            </form>
          </div>
        )}
      </div>

      <div className="dashboard-section">
        <h2>Available Rides ({availableRides.length})</h2>
        {availableRides.length === 0 ? (
          <div className="card">
            <p>No rides available at the moment.</p>
          </div>
        ) : (
          <div className="rides-grid">
            {availableRides.map((ride) => (
              <div key={ride.id} className="card ride-card">
                <h3>{ride.rider_name}</h3>
                <p><strong>Vehicle:</strong> {ride.vehicle_type} - {ride.vehicle_number}</p>
                <p><strong>Status:</strong> {ride.status}</p>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="dashboard-section">
        <h2>My Bookings</h2>
        {bookings.length === 0 ? (
          <div className="card">
            <p>No bookings yet. Book your first ride!</p>
          </div>
        ) : (
          <div className="bookings-list">
            {bookings.map((booking) => (
              <div key={booking.id} className="card booking-card">
                <div className="booking-header">
                  <h3>Booking #{booking.id.substring(0, 8)}</h3>
                  <span className={`status-badge status-${booking.status}`}>
                    {booking.status}
                  </span>
                </div>
                <div className="booking-details">
                  <p><strong>From:</strong> {booking.pickup_location}</p>
                  <p><strong>To:</strong> {booking.dropoff_location}</p>
                  {booking.fare && <p><strong>Fare:</strong> ${booking.fare.toFixed(2)}</p>}
                  {booking.distance && <p><strong>Distance:</strong> {booking.distance.toFixed(2)} km</p>}
                  <p><strong>Booked on:</strong> {new Date(booking.created_at).toLocaleString()}</p>
                </div>
                {booking.status === 'confirmed' && (
                  <button
                    className="btn btn-secondary"
                    onClick={() => handleCancelBooking(booking.id)}
                  >
                    Cancel Booking
                  </button>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default CustomerDashboard;
