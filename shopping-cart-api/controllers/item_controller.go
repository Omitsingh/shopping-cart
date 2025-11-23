package controllers

import (
    "net/http"

    "shopping-cart-api/config"
    "shopping-cart-api/models"
    "shopping-cart-api/utils"

    "github.com/gin-gonic/gin"
)

func GetAllItems(c *gin.Context) {
    var items []models.Item

    query := config.DB.Where("is_active = ?", true)

    category := c.Query("category")
    if category != "" {
        query = query.Where("category = ?", category)
    }

    if err := query.Find(&items).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch items")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Items retrieved", items)
}

func GetItemByID(c *gin.Context) {
    id := c.Param("id")
    var item models.Item

    if err := config.DB.First(&item, id).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Item not found")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Item retrieved", item)
}

func CreateItem(c *gin.Context) {
    var item models.Item

    if err := c.ShouldBindJSON(&item); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    if err := config.DB.Create(&item).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create item")
        return
    }

    utils.SuccessResponse(c, http.StatusCreated, "Item created", item)
}

func UpdateItem(c *gin.Context) {
    id := c.Param("id")
    var item models.Item

    if err := config.DB.First(&item, id).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Item not found")
        return
    }

    if err := c.ShouldBindJSON(&item); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    if err := config.DB.Save(&item).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update item")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Item updated", item)
}

func DeleteItem(c *gin.Context) {
    id := c.Param("id")
    var item models.Item

    if err := config.DB.First(&item, id).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "Item not found")
        return
    }

    if err := config.DB.Delete(&item).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete item")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Item deleted", nil)
}