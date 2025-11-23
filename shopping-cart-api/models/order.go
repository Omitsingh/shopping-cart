package models

import (
    "gorm.io/gorm"
    "time"
)

type Order struct {
    ID            uint           `gorm:"primaryKey" json:"id"`
    UserID        uint           `gorm:"not null;index" json:"user_id"`
    User          User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
    OrderItems    []OrderItem    `gorm:"foreignKey:OrderID" json:"order_items"`
    TotalAmount   float64        `gorm:"not null" json:"total_amount"`
    Status        string         `gorm:"default:'pending'" json:"status"`
    PaymentMethod string         `json:"payment_method"`
    PaymentStatus string         `gorm:"default:'pending'" json:"payment_status"`
    ShippingAddr  string         `json:"shipping_address"`
    CreatedAt     time.Time      `json:"created_at"`
    UpdatedAt     time.Time      `json:"updated_at"`
    DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

type OrderItem struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    OrderID   uint      `gorm:"not null;index" json:"order_id"`
    ItemID    uint      `gorm:"not null" json:"item_id"`
    Item      Item      `gorm:"foreignKey:ItemID" json:"item"`
    Quantity  int       `gorm:"not null" json:"quantity"`
    Price     float64   `gorm:"not null" json:"price"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateOrderInput struct {
    CartID        uint   `json:"cart_id"` // Optional: for cart-based orders
    PaymentMethod string `json:"payment_method" binding:"required"`
    ShippingAddr  string `json:"shipping_address" binding:"required"`
}