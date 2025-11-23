package models

import (
    "gorm.io/gorm"
    "time"
)

type User struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    Username  string         `gorm:"unique;not null" json:"username" binding:"required,min=3,max=50"`
    Email     string         `gorm:"unique;not null" json:"email" binding:"required,email"`
    Password  string         `gorm:"not null" json:"password,omitempty" binding:"required,min=6"`
    FullName  string         `json:"full_name" binding:"required"`
    Phone     string         `json:"phone"`
    Address   string         `json:"address"`
    Role      string         `gorm:"default:'customer'" json:"role"`
    Token     string         `json:"-"` // Store active token, hidden from JSON
    IsActive  bool           `gorm:"default:true" json:"is_active"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type LoginInput struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type RegisterInput struct {
    Username string `json:"username" binding:"required,min=3,max=50"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
    FullName string `json:"full_name" binding:"required"`
    Phone    string `json:"phone"`
    Address  string `json:"address"`
}