import React from 'react';
import './Navbar.css';

function Navbar({ user, onCart, onOrders, cartCount }) {
    return (
        <nav className="navbar">
            <div className="navbar-brand">
                <h1>Shopping Cart</h1>
            </div>
            <div className="navbar-user">
                <span>Welcome, <strong>{user.full_name}</strong></span>
            </div>
            <div className="navbar-actions">
                <button onClick={onCart} className="btn-cart">
                    Cart ({cartCount})
                </button>
                <button onClick={onOrders} className="btn-orders">
                    Order History
                </button>
            </div>
        </nav>
    );
}

export default Navbar;