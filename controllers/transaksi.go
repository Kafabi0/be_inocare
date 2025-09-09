package controllers

import (
    "BE2/config"
    "BE2/models"
    "github.com/gin-gonic/gin"
    "net/http"
)

// POST /transaksi
func CreateTransaksi(c *gin.Context) {
    var t models.Transaksi
    if err := c.ShouldBindJSON(&t); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := config.DB.Create(&t).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, t)
}

// GET /transaksi
func GetTransaksi(c *gin.Context) {
    var transaksi []models.Transaksi
    config.DB.Preload("Pasien").Find(&transaksi)
    c.JSON(http.StatusOK, transaksi)
}

// GET /chart/bar → total transaksi per bulan
func GetBarChart(c *gin.Context) {
    var result []struct {
        Bulan string `json:"bulan"`
        Total int    `json:"total"`
    }

    config.DB.Model(&models.Transaksi{}).
        Select("substr(tanggal_transaksi,1,7) as bulan, SUM(total) as total").
        Group("substr(tanggal_transaksi,1,7)").
        Order("substr(tanggal_transaksi,1,7)").
        Scan(&result)

    c.JSON(http.StatusOK, result)
}

// GET /chart/pie?bulan=YYYY-MM → distribusi transaksi per pasien
func GetPieChartPerBulan(c *gin.Context) {
    bulan := c.Query("bulan")
    var result []struct {
        Name  string `json:"name"`
        Total int    `json:"total"`
    }

    config.DB.Model(&models.Transaksi{}).
        Select("pasiens.name as name, SUM(transaksis.total) as total").
        Joins("JOIN pasiens ON pasiens.id = transaksis.pasien_id").
        Where("substr(transaksis.tanggal_transaksi,1,7) = ?", bulan).
        Group("pasiens.name").
        Scan(&result)

    c.JSON(http.StatusOK, result)
}
