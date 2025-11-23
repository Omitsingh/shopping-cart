package middleware

import (
    "net/http"
    "strings"

    "shopping-cart-api/config"
    "shopping-cart-api/models"
    "shopping-cart-api/utils"

    "github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
            c.Abort()
            return
        }

        tokenParts := strings.Split(authHeader, " ")
        if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization format")
            c.Abort()
            return
        }

        tokenString := tokenParts[1]

        // Validate JWT
        claims, err := utils.ValidateJWT(tokenString)
        if err != nil {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token")
            c.Abort()
            return
        }

        // Check if token matches stored token in database
        var user models.User
        if err := config.DB.Where("id = ? AND token = ?", claims.UserID, tokenString).First(&user).Error; err != nil {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Token invalid or user logged in from another device")
            c.Abort()
            return
        }

        c.Set("userID", claims.UserID)
        c.Set("username", claims.Username)
        c.Set("role", claims.Role)
        c.Next()
    }
}

func AdminMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        role, exists := c.Get("role")
        if !exists || role != "admin" {
            utils.ErrorResponse(c, http.StatusForbidden, "Admin access required")
            c.Abort()
            return
        }
        c.Next()
    }
}