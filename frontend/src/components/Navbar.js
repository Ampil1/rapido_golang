import React from 'react';
import { Link, useNavigate } from 'react-router-dom';
import './Navbar.css';

function Navbar() {
  const navigate = useNavigate();
  const userType = localStorage.getItem('userType');
  const userId = localStorage.getItem('userId');

  const handleLogout = () => {
    localStorage.removeItem('userId');
    localStorage.removeItem('userType');
    localStorage.removeItem('userName');
    navigate('/');
  };

  return (
    <nav className="navbar">
      <div className="navbar-container">
        <Link to="/" className="navbar-logo">
          🏍️ Rapido
        </Link>
        <div className="navbar-links">
          {userType === 'customer' && (
            <>
              <Link to="/customer/dashboard">Dashboard</Link>
              <span className="user-name">Welcome, {localStorage.getItem('userName')}</span>
              <button onClick={handleLogout} className="btn-logout">Logout</button>
            </>
          )}
          {userType === 'rider' && (
            <>
              <Link to="/rider/dashboard">Dashboard</Link>
              <span className="user-name">Welcome, {localStorage.getItem('userName')}</span>
              <button onClick={handleLogout} className="btn-logout">Logout</button>
            </>
          )}
          {!userType && (
            <>
              <Link to="/customer/login">Customer Login</Link>
              <Link to="/customer/register">Customer Register</Link>
              <Link to="/rider/login">Rider Login</Link>
              <Link to="/rider/register">Rider Register</Link>
            </>
          )}
        </div>
      </div>
    </nav>
  );
}

export default Navbar;
