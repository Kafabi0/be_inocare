package controllers

import (
	"BE2/config"
	"BE2/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"fmt"
	// "time"

)

// ==================== TRANSAKSI CRUD ====================

// POST /transaksi
func CreateTransaksi(c *gin.Context) {
    var t models.Transaksi
    if err := c.ShouldBindJSON(&t); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Bind gagal", "detail": err.Error()})
        return
    }

    fmt.Printf("DEBUG Transaksi: %+v\n", t) // <-- tambahkan log

    if err := config.DB.Create(&t).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "DB gagal", "detail": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, t)
}



// GET /transaksi
func GetTransaksi(c *gin.Context) {
	var transaksi []models.Transaksi
	if err := config.DB.Preload("Pasien").Find(&transaksi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transaksi)
}

// ==================== CHART PER PASIEN ====================

// GET /pasien/:id/chart → total transaksi per bulan untuk pasien tertentu
func GetChartTransaksiPasien(c *gin.Context) {
	pasienID := c.Param("id")
	var result []struct {
		Bulan string `json:"bulan"`
		Total int    `json:"total"`
	}

	// PostgreSQL: format YYYY-MM
	if err := config.DB.Model(&models.Transaksi{}).
		Select("TO_CHAR(tanggal_transaksi, 'YYYY-MM') as bulan, SUM(total) as total").
		Where("pasien_id = ?", pasienID).
		Group("bulan").
		Order("bulan").
		Scan(&result).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GET /pasien/:id/pie → distribusi transaksi per bulan untuk pasien tertentu
func GetPieTransaksiPasien(c *gin.Context) {
	pasienID := c.Param("id")
	var result []struct {
		Bulan string `json:"bulan"`
		Total int    `json:"total"`
	}

	if err := config.DB.Model(&models.Transaksi{}).
		Select("TO_CHAR(tanggal_transaksi, 'Mon') as bulan, SUM(total) as total").
		Where("pasien_id = ?", pasienID).
		Group("bulan").
		Order("MIN(tanggal_transaksi)").
		Scan(&result).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ==================== CHART GLOBAL (SEMUA PASIEN) ====================

// GET /chart/bar → total transaksi per bulan semua pasien
func GetBarChartAll(c *gin.Context) {
	var result []struct {
		Bulan string `json:"bulan"`
		Total int    `json:"total"`
	}

	if err := config.DB.Model(&models.Transaksi{}).
		Select("TO_CHAR(tanggal_transaksi, 'YYYY-MM') as bulan, SUM(total) as total").
		Group("bulan").
		Order("bulan").
		Scan(&result).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GET /chart/pie?bulan=YYYY-MM → distribusi transaksi per pasien (semua pasien)
func GetPieChartPerBulan(c *gin.Context) {
	bulan := c.Query("bulan")
	var result []struct {
		Name  string `json:"name"`
		Total int    `json:"total"`
	}

	if err := config.DB.Model(&models.Transaksi{}).
		Select("pasiens.name as name, SUM(transaksis.total) as total").
		Joins("JOIN pasiens ON pasiens.id = transaksis.pasien_id").
		Where("TO_CHAR(transaksis.tanggal_transaksi, 'YYYY-MM') = ?", bulan).
		Group("pasiens.name").
		Scan(&result).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
