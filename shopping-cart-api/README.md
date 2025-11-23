# Shopping Cart API - E-commerce Platform

A full-stack e-commerce shopping cart application built with Go (Gin + GORM) backend and React frontend.

## 🚀 Features

- User authentication with JWT tokens (single session per user)
- Product/Item management
- Shopping cart functionality
- Order processing
- RESTful API architecture
- React-based responsive UI

---

## 📋 Prerequisites

- Go 1.21 or higher
- Node.js 16+ and npm
- MySQL 8.0
- Postman (for API testing)

---

## 🛠️ Technology Stack

### Backend
- Framework: Gin (github.com/gin-gonic/gin)
- ORM: GORM (gorm.io/gorm)
- Database: MySQL 8.0
- Authentication: JWT (github.com/golang-jwt/jwt/v5)
- Password Hashing: bcrypt

### Frontend
- Framework: React 18
- HTTP Client: Axios
- Styling: CSS3

---

## 📁 Project Structure
```
shopping-cart-api/
├── config/           # Database configuration
├── controllers/      # Request handlers
├── middleware/       # Authentication & rate limiting
├── models/          # Database models
├── routes/          # API routes
├── utils/           # Helper functions (JWT, responses)
├── docs/            # API documentation & Postman collection
├── main.go          # Application entry point
├── .env             # Environment variables
└── README.md

shopping-cart-frontend/
├── src/
│   ├── components/  # React components (Login, ItemsList, Navbar)
│   ├── services/    # API service (axios)
│   ├── App.js       # Main app component
│   └── index.js     # Entry point
└── package.json
```

---

## 🚀 Backend Setup

### 1. Clone/Download the Project

### 2. Install Dependencies
go mod tidy


### 3. Configure Database
Create `.env` file in project root:
```env
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=YOUR_MYSQL_PASSWORD
DB_NAME=shopping_cart_db

JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRY=24h

SERVER_PORT=8080
GIN_MODE=debug
```

### 4. Create Database
mysql -u root -p
sql
CREATE DATABASE shopping_cart_db;
EXIT;


### 5. Run Backend Server
go run main.go
Server will start at: **http://localhost:8080**
You should see:

Database connected successfully!
Database migration completed!
Server starting on port 8080...


## 🎨 Frontend Setup

### 1. Navigate to Frontend Directory
cd C:\Users\omit2\OneDrive\Desktop\shopping-cart-frontend

### 2. Install Dependencies
npm install


### 3. Run Frontend
npm start

App will open at: **http://localhost:3000**


## 📡 API Endpoints

### User Management
- `POST /users` - Register new user
- `GET /users` - List all users
- `POST /users/login` - Login user (returns JWT token)
- `GET /profile` - Get logged-in user profile (requires token)

### Items Management
- `POST /items` - Create new item
- `GET /items` - List all items
- `GET /items/:id` - Get item by ID

### Cart Management (Requires Authentication)
- `POST /carts` - Add item to cart
- `GET /carts` - Get user's cart
- `PUT /carts/:id` - Update cart item quantity
- `DELETE /carts/:id` - Remove item from cart
- `DELETE /carts` - Clear entire cart

### Order Management (Requires Authentication)
- `POST /orders` - Create order from cart
- `GET /orders` - Get user's orders
- `GET /orders/:id` - Get specific order
- `PUT /orders/:id/cancel` - Cancel order


### Testing with Postman

### 1. Import Postman Collection

File location: `docs/Shopping_Cart_API.postman_collection.json`

1. Open Postman
2. Click **Import**
3. Select the JSON file
4. Collection will be imported with all endpoints

### 2. Test Flow

**Step 1: Register User**
POST http://localhost:8080/users
Body: {
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "full_name": "Test User",
    "phone": "1234567890",
    "address": "123 Main St"
}

**Step 2: Login**

POST http://localhost:8080/users/login
Body: {
    "username": "testuser",
    "password": "password123"
}
Response: { "token": "eyJhbG..." }
**Save this token!**

**Step 3: Create Items**

POST http://localhost:8080/items
Body: {
    "name": "Laptop",
    "description": "Gaming Laptop",
    "price": 1499.99,
    "stock": 10,
    "category": "Electronics"
}

**Step 4: Add to Cart (Use token in header)**

POST http://localhost:8080/carts
Headers: Authorization: Bearer YOUR_TOKEN
Body: {
    "item_id": 1,
    "quantity": 2
}


**Step 5: Create Order**
POST http://localhost:8080/orders
Headers: Authorization: Bearer YOUR_TOKEN
Body: {
    "payment_method": "Credit Card",
    "shipping_address": "123 Main St"
}



## 🎮 Using the React Frontend

### 1. Create Test Data

Run these PowerShell commands:
powershell
# Create user
Invoke-RestMethod -Uri "http://localhost:8080/users" -Method Post -ContentType "application/json" -Body '{"username":"omit singh","email":"omit@example.com","password":"delhi123","full_name":"Omit Singh","phone":"9876543210","address":"Delhi, India"}'

# Create items
Invoke-RestMethod -Uri "http://localhost:8080/items" -Method Post -ContentType "application/json" -Body '{"name":"Gaming Laptop","description":"High performance laptop","price":1499.99,"stock":10,"category":"Electronics"}'

Invoke-RestMethod -Uri "http://localhost:8080/items" -Method Post -ContentType "application/json" -Body '{"name":"Wireless Mouse","description":"Ergonomic mouse","price":29.99,"stock":50,"category":"Accessories"}'


### 2. Login to Frontend

1. Open http://localhost:3000
2. Login with: `omit singh` / `delhi123`
3. Browse items
4. Click "Add to Cart" on items
5. Click "Cart" to view cart
6. Click "Checkout" to place order
7. Click "Order History" to view orders



## Security Features

- Password hashing with bcrypt
- JWT token authentication
- Single session per user (token stored in database)
- Token validation on every protected request
- Rate limiting (5 requests/second)
- CORS protection
- Input validation



## Database Schema

### Users Table
- id, username, email, password, full_name, phone, address, role, token, is_active

### Items Table
- id, name, description, price, stock, category, image_url, is_active

### Carts Table
- id, user_id, item_id, quantity

### Orders Table
- id, user_id, total_amount, status, payment_method, payment_status, shipping_address

### Order Items Table
- id, order_id, item_id, quantity, price



##  Troubleshooting

### Backend won't start
- Check if port 8080 is available
- Verify MySQL is running
- Check database credentials in `.env`

### Frontend can't connect to backend
- Ensure backend is running on port 8080
- Check CORS settings
- Verify API base URL in `src/services/api.js`

### Login fails
- Verify user exists in database
- Check password is correct
- Check backend logs for errors



##  Author

**Omit Singh**
- Project: E-commerce Shopping Cart
- Backend: Go (Gin + GORM)
- Frontend: React
- Database: MySQL



## License

This project is created for educational/assessment purposes.



## Acknowledgments

- Gin Web Framework
- GORM ORM
- React Team
- JWT Authentication