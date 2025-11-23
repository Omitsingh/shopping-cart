package models

import (
    "gorm.io/gorm"
    "time"
)

type Item struct {
    ID          uint           `gorm:"primaryKey" json:"id"`
    Name        string         `gorm:"not null" json:"name" binding:"required"`
    Description string         `json:"description"`
    Price       float64        `gorm:"not null" json:"price" binding:"required,gt=0"`
    Stock       int            `gorm:"default:0" json:"stock" binding:"gte=0"`
    Category    string         `json:"category"`
    ImageURL    string         `json:"image_url"`
    IsActive    bool           `gorm:"default:true" json:"is_active"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}