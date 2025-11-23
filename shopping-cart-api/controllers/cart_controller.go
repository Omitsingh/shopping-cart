package controllers

import (
    "net/http"

    "shopping-cart-api/config"
    "shopping-cart-api/models"
    "shopping-cart-api/utils"

    "github.com/gin-gonic/gin"
)

func AddToCart(c *gin.Context) {
    userID, _ := c.Get("userID")

    var input models.AddToCartInput

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    var item models.Item
    if err := config.DB.First(&item, input.ItemID).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Item not found")
        return
    }

    if !item.IsActive {
        utils.ErrorResponse(c, http.StatusBadRequest, "Item is not available")
        return
    }

    if item.Stock < input.Quantity {
        utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock")
        return
    }

    var existingCart models.Cart
    err := config.DB.Where("user_id = ? AND item_id = ?", userID, input.ItemID).First(&existingCart).Error

    if err == nil {
        newQuantity := existingCart.Quantity + input.Quantity
        if item.Stock < newQuantity {
            utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock")
            return
        }
        existingCart.Quantity = newQuantity
        config.DB.Save(&existingCart)
        
        config.DB.Preload("Item").First(&existingCart, existingCart.ID)
        utils.SuccessResponse(c, http.StatusOK, "Cart updated successfully", existingCart)
        return
    }

    cart := models.Cart{
        UserID:   userID.(uint),
        ItemID:   input.ItemID,
        Quantity: input.Quantity,
    }

    if err := config.DB.Create(&cart).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add to cart")
        return
    }

    config.DB.Preload("Item").First(&cart, cart.ID)
    utils.SuccessResponse(c, http.StatusCreated, "Added to cart successfully", cart)
}

func GetCart(c *gin.Context) {
    userID, _ := c.Get("userID")

    var cartItems []models.Cart
    if err := config.DB.Preload("Item").Where("user_id = ?", userID).Find(&cartItems).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart")
        return
    }

    var response []models.CartResponse
    var total float64

    for _, item := range cartItems {
        if !item.Item.IsActive {
            continue
        }

        subtotal := float64(item.Quantity) * item.Item.Price
        total += subtotal

        response = append(response, models.CartResponse{
            ID:       item.ID,
            CartID:   item.ID,
            ItemID:   item.ItemID,
            Item:     item.Item,
            Quantity: item.Quantity,
            Subtotal: subtotal,
        })
    }

    utils.SuccessResponse(c, http.StatusOK, "Cart retrieved successfully", gin.H{
        "items": response,
        "total": total,
        "count": len(response),
    })
}

func UpdateCartItem(c *gin.Context) {
    userID, _ := c.Get("userID")
    id := c.Param("id")

    var input struct {
        Quantity int `json:"quantity" binding:"required,gte=1"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    var cart models.Cart
    if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&cart).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Cart item not found")
        return
    }

    var item models.Item
    if err := config.DB.First(&item, cart.ItemID).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Item not found")
        return
    }

    if item.Stock < input.Quantity {
        utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock")
        return
    }

    cart.Quantity = input.Quantity
    if err := config.DB.Save(&cart).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart")
        return
    }

    config.DB.Preload("Item").First(&cart, cart.ID)
    utils.SuccessResponse(c, http.StatusOK, "Cart updated successfully", cart)
}

func RemoveFromCart(c *gin.Context) {
    userID, _ := c.Get("userID")
    id := c.Param("id")

    var cart models.Cart
    if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&cart).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Cart item not found")
        return
    }

    if err := config.DB.Delete(&cart).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove item")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Item removed from cart successfully", nil)
}

func ClearCart(c *gin.Context) {
    userID, _ := c.Get("userID")

    if err := config.DB.Where("user_id = ?", userID).Delete(&models.Cart{}).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to clear cart")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Cart cleared successfully", nil)
}