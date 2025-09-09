package controllers

import (
    "BE2/config"
    "BE2/models"
    "github.com/gin-gonic/gin"
    "net/http"
    // "strconv"
)

// GET /pasien → list semua pasien + transaksi
func GetAllPasien(c *gin.Context) {
    var pasien []models.Pasien
    config.DB.Preload("Transaksi").Find(&pasien)
    c.JSON(http.StatusOK, pasien)
}

// GET /pasien/:id → detail pasien + transaksi
func GetPasienByID(c *gin.Context) {
    id := c.Param("id")
    var pasien models.Pasien

    if err := config.DB.Preload("Transaksi").First(&pasien, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pasien not found"})
        return
    }

    c.JSON(http.StatusOK, pasien)
}

// POST /pasien → buat pasien baru
func CreatePasien(c *gin.Context) {
    var pasien models.Pasien
    if err := c.ShouldBindJSON(&pasien); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := config.DB.Create(&pasien).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, pasien)
}

// PUT /pasien/:id → update data pasien
func UpdatePasien(c *gin.Context) {
    id := c.Param("id")
    var pasien models.Pasien

    if err := config.DB.First(&pasien, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pasien not found"})
        return
    }

    if err := c.ShouldBindJSON(&pasien); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    config.DB.Save(&pasien)
    c.JSON(http.StatusOK, pasien)
}

// DELETE /pasien/:id → hapus pasien
func DeletePasien(c *gin.Context) {
    id := c.Param("id")
    var pasien models.Pasien

    if err := config.DB.First(&pasien, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pasien not found"})
        return
    }

    config.DB.Delete(&pasien)
    c.JSON(http.StatusOK, gin.H{"message": "Pasien deleted"})
}

// GET /pasien/:id/chart → chart transaksi pasien tertentu
func GetChartTransaksiPasien(c *gin.Context) {
    id := c.Param("id")
    var result []struct {
        Bulan string `json:"bulan"`
        Total int    `json:"total"`
    }

    config.DB.Model(&models.Transaksi{}).
        Select("substr(tanggal_transaksi,1,7) as bulan, SUM(total) as total").
        Where("pasien_id = ?", id).
        Group("substr(tanggal_transaksi,1,7)").
        Order("substr(tanggal_transaksi,1,7)").
        Scan(&result)

    c.JSON(http.StatusOK, result)
}

// GET /pasien/:id/pie?bulan=YYYY-MM → pie chart transaksi pasien per bulan
func GetPieTransaksiPasien(c *gin.Context) {
    id := c.Param("id")
    bulan := c.Query("bulan")
    var result []struct {
        Total int `json:"total"`
    }

    config.DB.Model(&models.Transaksi{}).
        Select("SUM(total) as total").
        Where("pasien_id = ? AND substr(tanggal_transaksi,1,7) = ?", id, bulan).
        Scan(&result)

    c.JSON(http.StatusOK, result)
}
