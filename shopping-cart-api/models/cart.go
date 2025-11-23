package models

import (
    "time"
)

type Cart struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    UserID    uint      `gorm:"not null;index" json:"user_id"`
    User      User      `gorm:"foreignKey:UserID" json:"-"`
    ItemID    uint      `gorm:"not null" json:"item_id"`
    Item      Item      `gorm:"foreignKey:ItemID" json:"item"`
    Quantity  int       `gorm:"default:1" json:"quantity" binding:"required,gte=1"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CartResponse struct {
    ID       uint    `json:"id"`
    CartID   uint    `json:"cart_id"`
    ItemID   uint    `json:"item_id"`
    Item     Item    `json:"item"`
    Quantity int     `json:"quantity"`
    Subtotal float64 `json:"subtotal"`
}

type AddToCartInput struct {
    ItemID   uint `json:"item_id" binding:"required"`
    Quantity int  `json:"quantity" binding:"required,gte=1"`
}
