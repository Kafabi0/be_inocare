package main

import (
    "BE2/config"
    "BE2/models"
    "BE2/routes"
    "github.com/gin-gonic/gin"
    "log"
)

func main() {
    // 1️⃣ Connect ke database
    config.ConnectDB()

    // 2️⃣ AutoMigrate semua model
    if err := config.DB.AutoMigrate(
        &models.User{},
        &models.Patient{},
        &models.Contact{},
        &models.Pasien{},      // model pasien untuk transaksi
        &models.Transaksi{},   // model transaksi
    ); err != nil {
        log.Fatal("Migration failed:", err)
    }

    // 3️⃣ Buat instance Gin
    r := gin.Default()

    // 4️⃣ Setup routes
    routes.SetupRoutes(r)

    // 5️⃣ Jalankan server
    log.Println("Server running at http://0.0.0.0:8080")
    if err := r.Run(":8080"); err != nil {
        log.Fatal("Failed to run server:", err)
    }
}
