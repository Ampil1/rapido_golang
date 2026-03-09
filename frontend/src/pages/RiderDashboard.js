import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { riderAPI, bookingAPI } from '../services/api';
import './Dashboard.css';

function RiderDashboard() {
  const navigate = useNavigate();
  const riderId = localStorage.getItem('userId');
  const [rider, setRider] = useState(null);
  const [bookings, setBookings] = useState([]);
  const [isActive, setIsActive] = useState(false);
  const [location, setLocation] = useState({
    latitude: '',
    longitude: '',
  });
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    if (!riderId) {
      navigate('/rider/login');
      return;
    }
    loadRiderData();
    loadBookings();
  }, [riderId, navigate]);

  const loadRiderData = async () => {
    try {
      const response = await riderAPI.getRider(riderId);
      setRider(response.data);
      setIsActive(response.data.is_active);
    } catch (err) {
      console.error('Failed to load rider data:', err);
    }
  };

  const loadBookings = async () => {
    try {
      const response = await bookingAPI.getRiderBookings(riderId);
      setBookings(response.data);
    } catch (err) {
      console.error('Failed to load bookings:', err);
    }
  };

  const handleLocationChange = (e) => {
    setLocation({
      ...location,
      [e.target.name]: e.target.value,
    });
  };

  const handleActivateRide = async () => {
    setError('');
    setSuccess('');

    if (!location.latitude || !location.longitude) {
      setError('Please provide your current location (latitude and longitude)');
      return;
    }

    try {
      const response = await riderAPI.activateRide(riderId, {
        latitude: parseFloat(location.latitude),
        longitude: parseFloat(location.longitude),
      });
      setIsActive(true);
      setSuccess('Ride activated successfully! You are now available for bookings.');
      loadRiderData();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to activate ride. Please try again.');
    }
  };

  const handleDeactivateRide = async () => {
    if (window.confirm('Are you sure you want to deactivate your ride?')) {
      try {
        await riderAPI.deactivateRide(riderId);
        setIsActive(false);
        setSuccess('Ride deactivated successfully.');
        loadRiderData();
        loadBookings();
      } catch (err) {
        setError('Failed to deactivate ride. Please try again.');
      }
    }
  };

  if (!rider) {
    return <div className="container">Loading...</div>;
  }

  return (
    <div className="container">
      <h1>Rider Dashboard</h1>

      {error && <div className="error-message">{error}</div>}
      {success && <div className="success-message">{success}</div>}

      <div className="dashboard-section">
        <div className="card">
          <h2>Rider Information</h2>
          <div className="rider-info">
            <p><strong>Name:</strong> {rider.name}</p>
            <p><strong>Email:</strong> {rider.email}</p>
            <p><strong>Phone:</strong> {rider.phone}</p>
            <p><strong>Vehicle Type:</strong> {rider.vehicle_type}</p>
            <p><strong>Vehicle Number:</strong> {rider.vehicle_number}</p>
            <p><strong>License Number:</strong> {rider.license_number}</p>
            <p>
              <strong>Status:</strong>{' '}
              <span className={`status-badge ${isActive ? 'status-active' : 'status-inactive'}`}>
                {isActive ? 'Active' : 'Inactive'}
              </span>
            </p>
          </div>
        </div>
      </div>

      <div className="dashboard-section">
        <h2>Ride Control</h2>
        {!isActive ? (
          <div className="card">
            <h3>Activate Your Ride</h3>
            <p>Enter your current location to start accepting ride requests.</p>
            <div className="form-group">
              <label>Latitude</label>
              <input
                type="number"
                step="any"
                name="latitude"
                value={location.latitude}
                onChange={handleLocationChange}
                placeholder="e.g., 40.785091"
                required
              />
            </div>
            <div className="form-group">
              <label>Longitude</label>
              <input
                type="number"
                step="any"
                name="longitude"
                value={location.longitude}
                onChange={handleLocationChange}
                placeholder="e.g., -73.968285"
                required
              />
            </div>
            <button className="btn btn-primary" onClick={handleActivateRide}>
              Activate Ride
            </button>
          </div>
        ) : (
          <div className="card">
            <h3>You are currently active</h3>
            <p>You are accepting ride requests. Customers can now book rides with you.</p>
            <button className="btn btn-secondary" onClick={handleDeactivateRide}>
              Deactivate Ride
            </button>
          </div>
        )}
      </div>

      <div className="dashboard-section">
        <h2>My Bookings ({bookings.length})</h2>
        {bookings.length === 0 ? (
          <div className="card">
            <p>No bookings yet. Activate your ride to start receiving bookings!</p>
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
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default RiderDashboard;
