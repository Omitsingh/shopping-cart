package controllers

import (
    "net/http"

    "shopping-cart-api/config"
    "shopping-cart-api/models"
    "shopping-cart-api/utils"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

func CreateOrder(c *gin.Context) {
    userID, _ := c.Get("userID")

    var input models.CreateOrderInput

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    var cartItems []models.Cart
    if err := config.DB.Preload("Item").Where("user_id = ?", userID).Find(&cartItems).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart")
        return
    }

    if len(cartItems) == 0 {
        utils.ErrorResponse(c, http.StatusBadRequest, "Cart is empty")
        return
    }

    var total float64
    var orderItems []models.OrderItem

    for _, item := range cartItems {
        if item.Item.Stock < item.Quantity {
            utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock for "+item.Item.Name)
            return
        }

        subtotal := float64(item.Quantity) * item.Item.Price
        total += subtotal

        orderItems = append(orderItems, models.OrderItem{
            ItemID:   item.ItemID,
            Quantity: item.Quantity,
            Price:    item.Item.Price,
        })
    }

    order := models.Order{
        UserID:        userID.(uint),
        TotalAmount:   total,
        Status:        "pending",
        PaymentMethod: input.PaymentMethod,
        PaymentStatus: "pending",
        ShippingAddr:  input.ShippingAddr,
        OrderItems:    orderItems,
    }

    tx := config.DB.Begin()

    if err := tx.Create(&order).Error; err != nil {
        tx.Rollback()
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create order")
        return
    }

    for _, item := range cartItems {
        if err := tx.Model(&models.Item{}).Where("id = ?", item.ItemID).
            Update("stock", gorm.Expr("stock - ?", item.Quantity)).Error; err != nil {
            tx.Rollback()
            utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update stock")
            return
        }
    }

    if err := tx.Where("user_id = ?", userID).Delete(&models.Cart{}).Error; err != nil {
        tx.Rollback()
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to clear cart")
        return
    }

    tx.Commit()

    config.DB.Preload("OrderItems.Item").First(&order, order.ID)

    utils.SuccessResponse(c, http.StatusCreated, "Order created successfully", order)
}

func GetOrders(c *gin.Context) {
    userID, _ := c.Get("userID")

    var orders []models.Order
    if err := config.DB.Preload("OrderItems.Item").Where("user_id = ?", userID).
        Order("created_at DESC").Find(&orders).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Orders retrieved successfully", orders)
}

func GetOrderByID(c *gin.Context) {
    userID, _ := c.Get("userID")
    id := c.Param("id")

    var order models.Order
    if err := config.DB.Preload("OrderItems.Item").
        Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Order not found")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Order retrieved successfully", order)
}

func CancelOrder(c *gin.Context) {
    userID, _ := c.Get("userID")
    id := c.Param("id")

    var order models.Order
    if err := config.DB.Preload("OrderItems").
        Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Order not found")
        return
    }

    if order.Status != "pending" {
        utils.ErrorResponse(c, http.StatusBadRequest, "Cannot cancel order with status: "+order.Status)
        return
    }

    tx := config.DB.Begin()

    order.Status = "cancelled"
    if err := tx.Save(&order).Error; err != nil {
        tx.Rollback()
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to cancel order")
        return
    }

    for _, item := range order.OrderItems {
        if err := tx.Model(&models.Item{}).Where("id = ?", item.ItemID).
            Update("stock", gorm.Expr("stock + ?", item.Quantity)).Error; err != nil {
            tx.Rollback()
            utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to restore stock")
            return
        }
    }

    tx.Commit()

    utils.SuccessResponse(c, http.StatusOK, "Order cancelled successfully", order)
}

func GetAllOrders(c *gin.Context) {
    var orders []models.Order

    query := config.DB.Preload("OrderItems.Item").Preload("User")

    status := c.Query("status")
    if status != "" {
        query = query.Where("status = ?", status)
    }

    paymentStatus := c.Query("payment_status")
    if paymentStatus != "" {
        query = query.Where("payment_status = ?", paymentStatus)
    }

    if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Orders retrieved successfully", orders)
}

func UpdateOrderStatus(c *gin.Context) {
    id := c.Param("id")

    var input struct {
        Status        string `json:"status" binding:"required"`
        PaymentStatus string `json:"payment_status"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    validStatuses := map[string]bool{
        "pending":    true,
        "processing": true,
        "shipped":    true,
        "delivered":  true,
        "cancelled":  true,
    }

    if !validStatuses[input.Status] {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order status")
        return
    }

    var order models.Order
    if err := config.DB.First(&order, id).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Order not found")
        return
    }

    order.Status = input.Status
    if input.PaymentStatus != "" {
        validPaymentStatuses := map[string]bool{
            "pending": true,
            "paid":    true,
            "failed":  true,
        }
        if !validPaymentStatuses[input.PaymentStatus] {
            utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment status")
            return
        }
        order.PaymentStatus = input.PaymentStatus
    }

    if err := config.DB.Save(&order).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update order")
        return
    }

    config.DB.Preload("OrderItems.Item").Preload("User").First(&order, order.ID)

    utils.SuccessResponse(c, http.StatusOK, "Order updated successfully", order)
}
