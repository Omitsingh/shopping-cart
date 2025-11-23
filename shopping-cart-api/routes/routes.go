package routes

import (
    "shopping-cart-api/controllers"
    "shopping-cart-api/middleware"

    "github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
    // Public routes
    api := r.Group("/")
    {
        // User routes
        api.POST("/users", controllers.RegisterUser)
        api.POST("/users/login", controllers.LoginUser)
        api.GET("/users", controllers.GetAllUsers)  // LIST ALL USERS

        // Items (public)
        api.GET("/items", controllers.GetAllItems)
        api.GET("/items/:id", controllers.GetItemByID)
        api.POST("/items", controllers.CreateItem)
    }

    // Protected routes - require authentication
    protected := r.Group("/")
    protected.Use(middleware.AuthMiddleware())
    {
        // Profile
        protected.GET("/profile", controllers.GetProfile)

        // Cart routes
        protected.POST("/carts", controllers.AddToCart)
        protected.GET("/carts", controllers.GetCart)
        protected.PUT("/carts/:id", controllers.UpdateCartItem)
        protected.DELETE("/carts/:id", controllers.RemoveFromCart)
        protected.DELETE("/carts", controllers.ClearCart)
        
        // Order routes
        protected.POST("/orders", controllers.CreateOrder)
        protected.GET("/orders", controllers.GetOrders)
        protected.GET("/orders/:id", controllers.GetOrderByID)
        protected.PUT("/orders/:id/cancel", controllers.CancelOrder)
    }
}