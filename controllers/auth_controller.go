package controllers

import (
    "BE2/config"
    "BE2/models"
    "BE2/utils"
    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "net/http"
)

// Register User
func RegisterUser(c *gin.Context) {
    var input struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.RespondError(c, http.StatusBadRequest, "Invalid input")
        return
    }

    // Hash password
    hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

    user := models.User{
        Email:    input.Email,
        Password: string(hashed),
        Role:     "patient",
    }

    if err := config.DB.Create(&user).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to register")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "message": "User registered successfully",
        "data": gin.H{
            "id":    user.ID,
            "email": user.Email,
            "role":  user.Role,
        },
    })
}

// Login User
func LoginUser(c *gin.Context) {
    var input struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        utils.RespondError(c, http.StatusBadRequest, "Invalid input")
        return
    }

    var user models.User
    if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
        utils.RespondError(c, http.StatusUnauthorized, "Invalid email or password")
        return
    }

    // Cek password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
        utils.RespondError(c, http.StatusUnauthorized, "Invalid email or password")
        return
    }

    // (opsional) generate token JWT
    token, _ := utils.GenerateJWT(user.ID, user.Role)

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "message": "Login successful",
        "token":   token,
        "user": gin.H{
            "id":    user.ID,
            "email": user.Email,
            "role":  user.Role,
        },
    })
}
