import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import Navbar from './components/Navbar';
import CustomerRegister from './pages/CustomerRegister';
import CustomerLogin from './pages/CustomerLogin';
import RiderRegister from './pages/RiderRegister';
import RiderLogin from './pages/RiderLogin';
import CustomerDashboard from './pages/CustomerDashboard';
import RiderDashboard from './pages/RiderDashboard';
import './App.css';

function App() {
  return (
    <Router>
      <div className="App">
        <Navbar />
        <Routes>
          <Route path="/" element={<Navigate to="/customer/login" replace />} />
          <Route path="/customer/register" element={<CustomerRegister />} />
          <Route path="/customer/login" element={<CustomerLogin />} />
          <Route path="/customer/dashboard" element={<CustomerDashboard />} />
          <Route path="/rider/register" element={<RiderRegister />} />
          <Route path="/rider/login" element={<RiderLogin />} />
          <Route path="/rider/dashboard" element={<RiderDashboard />} />
        </Routes>
      </div>
    </Router>
  );
}

export default App;
