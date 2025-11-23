package controllers

import (
    "net/http"

    "shopping-cart-api/config"
    "shopping-cart-api/models"
    "shopping-cart-api/utils"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
)

func RegisterUser(c *gin.Context) {
    var input models.RegisterInput

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    var existingUser models.User
    if err := config.DB.Where("username = ? OR email = ?", input.Username, input.Email).First(&existingUser).Error; err == nil {
        utils.ErrorResponse(c, http.StatusConflict, "Username or email already exists")
        return
    }

    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Error processing password")
        return
    }

    user := models.User{
        Username: input.Username,
        Email:    input.Email,
        Password: string(hashedPassword),
        FullName: input.FullName,
        Phone:    input.Phone,
        Address:  input.Address,
        Role:     "customer",
        IsActive: true,
    }

    if err := config.DB.Create(&user).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user")
        return
    }

    user.Password = ""
    utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", user)
}

func LoginUser(c *gin.Context) {
    var input models.LoginInput

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid credentials")
        return
    }

    var user models.User
    if err := config.DB.Where("username = ? OR email = ?", input.Username, input.Username).First(&user).Error; err != nil {
        utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
        return
    }

    if !user.IsActive {
        utils.ErrorResponse(c, http.StatusForbidden, "Account is inactive")
        return
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
        utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
        return
    }

    token, err := utils.GenerateJWT(user.ID, user.Username, user.Role)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token")
        return
    }

    user.Token = token
    config.DB.Model(&user).Update("token", token)

    user.Password = ""
    utils.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
        "token": token,
        "user":  user,
    })
}

func GetProfile(c *gin.Context) {
    userID, _ := c.Get("userID")

    var user models.User
    if err := config.DB.First(&user, userID).Error; err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "User not found")
        return
    }

    user.Password = ""
    utils.SuccessResponse(c, http.StatusOK, "Profile retrieved", user)
}

func GetAllUsers(c *gin.Context) {
    var users []models.User
    
    if err := config.DB.Find(&users).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch users")
        return
    }
    
    // Remove passwords from all users
    for i := range users {
        users[i].Password = ""
        users[i].Token = ""
    }
    
    utils.SuccessResponse(c, http.StatusOK, "Users retrieved", users)
}