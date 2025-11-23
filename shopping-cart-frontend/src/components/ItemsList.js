import React, { useState, useEffect } from 'react';
import { itemsAPI, cartAPI, ordersAPI } from '../services/api';
import Navbar from './Navbar';
import './ItemsList.css';

function ItemsList() {
    const [items, setItems] = useState([]);
    const [cart, setCart] = useState([]);
    const [loading, setLoading] = useState(true);
    const user = JSON.parse(localStorage.getItem('user'));

    useEffect(() => {
        loadItems();
        loadCart();
    }, []);

    const loadItems = async () => {
        try {
            const response = await itemsAPI.getAll();
            setItems(response.data.data);
        } catch (error) {
            console.error('Error loading items:', error);
        } finally {
            setLoading(false);
        }
    };

    const loadCart = async () => {
        try {
            const response = await cartAPI.getCart();
            setCart(response.data.data.items || []);
        } catch (error) {
            console.error('Error loading cart:', error);
        }
    };

    const handleAddToCart = async (itemId) => {
        try {
            await cartAPI.addToCart(itemId, 1);
            loadCart();
            alert('Item added to cart!');
        } catch (error) {
            alert('Failed to add item to cart');
            console.error('Error:', error);
        }
    };

    const handleViewCart = async () => {
        try {
            const response = await cartAPI.getCart();
            const cartData = response.data.data;
            
            if (cartData.items.length === 0) {
                alert('Your cart is empty!');
                return;
            }

            let cartMessage = 'Your Cart:\n\n';
            cartData.items.forEach(item => {
                cartMessage += item.item.name + ' - Qty: ' + item.quantity + ' - $' + item.subtotal.toFixed(2) + '\n';
            });
            cartMessage += '\nTotal: $' + cartData.total.toFixed(2);
            
            alert(cartMessage);
        } catch (error) {
            alert('Failed to load cart');
            console.error('Error:', error);
        }
    };

    const handleOrderHistory = async () => {
        try {
            const response = await ordersAPI.getOrders();
            const orders = response.data.data;
            
            if (orders.length === 0) {
                alert('No orders yet!');
                return;
            }

            let ordersMessage = 'Your Orders:\n\n';
            orders.forEach(order => {
                ordersMessage += 'Order #' + order.id + ' - $' + order.total_amount.toFixed(2) + ' - Status: ' + order.status + '\n';
            });
            
            alert(ordersMessage);
        } catch (error) {
            alert('Failed to load orders');
            console.error('Error:', error);
        }
    };

    const handleCheckout = async () => {
        if (cart.length === 0) {
            alert('Your cart is empty!');
            return;
        }

        const confirmed = window.confirm('Proceed to checkout?');
        if (!confirmed) return;

        try {
            await ordersAPI.createOrder('Credit Card', user.address || '123 Main St');
            alert('Order successful!');
            loadCart();
            loadItems();
        } catch (error) {
            alert('Failed to create order');
            console.error('Error:', error);
        }
    };

    if (loading) {
        return <div className="loading">Loading items...</div>;
    }

    return (
        <div className="items-container">
            <Navbar 
                user={user} 
                onCart={handleViewCart}
                onOrders={handleOrderHistory}
                cartCount={cart.length}
            />
            
            <div className="checkout-section">
                <button onClick={handleCheckout} className="btn-checkout">
                    Checkout ({cart.length} items)
                </button>
            </div>

            <div className="items-grid">
                {items.map((item) => (
                    <div key={item.id} className="item-card">
                        <div className="item-image">
                            {item.image_url ? (
                                <img src={item.image_url} alt={item.name} />
                            ) : (
                                <div className="placeholder-image">📦</div>
                            )}
                        </div>
                        <div className="item-details">
                            <h3>{item.name}</h3>
                            <p className="item-description">{item.description}</p>
                            <p className="item-category">Category: {item.category}</p>
                            <div className="item-footer">
                                <span className="item-price">${item.price.toFixed(2)}</span>
                                <span className="item-stock">Stock: {item.stock}</span>
                            </div>
                            <button 
                                onClick={() => handleAddToCart(item.id)}
                                className="btn-add-cart"
                                disabled={item.stock === 0}
                            >
                                {item.stock === 0 ? 'Out of Stock' : 'Add to Cart'}
                            </button>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}

export default ItemsList;