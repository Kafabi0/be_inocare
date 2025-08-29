package main

import (
    "BE2/config"
    "BE2/models"
    "BE2/routes"
    "github.com/gin-gonic/gin"
    "log"
)

func main() {
    config.ConnectDB()

    if err := config.DB.AutoMigrate(
    &models.User{},     // ← tambahkan User
    &models.Patient{},  // ← tambahkan Patient
    &models.Contact{},  // Contact tetap ada
); err != nil {
    log.Fatal("Migration failed:", err)
}


    r := gin.Default()

    routes.SetupRoutes(r)

    log.Println("Server running at http://localhost:8080")
    r.Run(":8080")
}
