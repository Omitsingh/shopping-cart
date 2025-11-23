import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080';

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
});

api.interceptors.request.use((config) => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
});

export const authAPI = {
    login: (username, password) => 
        api.post('/users/login', { username, password }),
    register: (userData) => 
        api.post('/users', userData),
};

export const itemsAPI = {
    getAll: () => api.get('/items'),
    getById: (id) => api.get(`/items/${id}`),
    create: (itemData) => api.post('/items', itemData),
};

export const cartAPI = {
    getCart: () => api.get('/carts'),
    addToCart: (item_id, quantity) => 
        api.post('/carts', { item_id, quantity }),
    updateCart: (id, quantity) => 
        api.put(`/carts/${id}`, { quantity }),
    removeFromCart: (id) => api.delete(`/carts/${id}`),
    clearCart: () => api.delete('/carts'),
};

export const ordersAPI = {
    createOrder: (payment_method, shipping_address) => 
        api.post('/orders', { payment_method, shipping_address }),
    getOrders: () => api.get('/orders'),
    getOrderById: (id) => api.get(`/orders/${id}`),
    cancelOrder: (id) => api.put(`/orders/${id}/cancel`),
};

export default api;