package controllers

import (
    "BE2/config"
    "BE2/models"
    "BE2/utils"
    "github.com/gin-gonic/gin"
    "net/http"
)

func SubmitContact(c *gin.Context) {
    var input models.Contact
    if err := c.ShouldBindJSON(&input); err != nil {
        utils.RespondError(c, http.StatusBadRequest, "Invalid input")
        return
    }

    contact := models.Contact{
        Name:    input.Name,
        Email:   input.Email,
        Message: input.Message,
    }

    if err := config.DB.Create(&contact).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to save message")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "message": "Message sent successfully",
        "data":    contact,
    })
}
func GetFeedbacks(c *gin.Context) {
    var feedbacks []models.Contact
    if err := config.DB.Find(&feedbacks).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to fetch feedbacks")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "data": feedbacks,
    })
}
