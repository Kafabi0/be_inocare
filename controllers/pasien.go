package controllers

import (
    "BE2/config"
    "BE2/models"
    "github.com/gin-gonic/gin"
    "net/http"
    "os"
	"path/filepath"
	"time"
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

	// Ambil data form
	pasien.Name = c.PostForm("name")
	pasien.JenisKelamin = c.PostForm("jenis_kelamin")
	pasien.NIK = c.PostForm("nik")
	pasien.Alamat = c.PostForm("alamat")
	pasien.NoTelp = c.PostForm("no_telp")
	pasien.Email = c.PostForm("email")
	pasien.TanggalLahir = c.PostForm("tanggal_lahir")

	// Handle file foto
	file, err := c.FormFile("foto")
	if err == nil {
		// buat folder upload jika belum ada
		os.MkdirAll("uploads/pasien", os.ModePerm)

		// nama unik biar nggak bentrok
		filename := time.Now().Format("20060102150405") + "_" + filepath.Base(file.Filename)
		path := filepath.Join("uploads/pasien", filename)

		if err := c.SaveUploadedFile(file, path); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// simpan path ke database
		pasien.Foto = path
	}

	if err := config.DB.Create(&pasien).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pasien)
}

// PUT /pasien/:id → update data + upload foto baru
func UpdatePasien(c *gin.Context) {
	id := c.Param("id")
	var pasien models.Pasien

	if err := config.DB.First(&pasien, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pasien not found"})
		return
	}

	// Update field dari form
	pasien.Name = c.PostForm("name")
	pasien.JenisKelamin = c.PostForm("jenis_kelamin")
	pasien.NIK = c.PostForm("nik")
	pasien.Alamat = c.PostForm("alamat")
	pasien.NoTelp = c.PostForm("no_telp")
	pasien.Email = c.PostForm("email")
	pasien.TanggalLahir = c.PostForm("tanggal_lahir")

	// Upload foto baru jika ada
	file, err := c.FormFile("foto")
	if err == nil {
		os.MkdirAll("uploads/pasien", os.ModePerm)
		filename := time.Now().Format("20060102150405") + "_" + filepath.Base(file.Filename)
		path := filepath.Join("uploads/pasien", filename)

		if err := c.SaveUploadedFile(file, path); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// hapus foto lama jika ada
		if pasien.Foto != "" {
			_ = os.Remove(pasien.Foto)
		}

		pasien.Foto = path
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
// func GetChartTransaksiPasien(c *gin.Context) {
//     id := c.Param("id")
//     var result []struct {
//         Bulan string `json:"bulan"`
//         Total int    `json:"total"`
//     }

//     config.DB.Model(&models.Transaksi{}).
//         Select("substr(tanggal_transaksi,1,7) as bulan, SUM(total) as total").
//         Where("pasien_id = ?", id).
//         Group("substr(tanggal_transaksi,1,7)").
//         Order("substr(tanggal_transaksi,1,7)").
//         Scan(&result)

//     c.JSON(http.StatusOK, result)
// }

// GET /pasien/:id/pie?bulan=YYYY-MM → pie chart transaksi pasien per bulan
// func GetPieTransaksiPasien(c *gin.Context) {
//     id := c.Param("id")
//     bulan := c.Query("bulan")
//     var result []struct {
//         Total int `json:"total"`
//     }

//     config.DB.Model(&models.Transaksi{}).
//         Select("SUM(total) as total").
//         Where("pasien_id = ? AND substr(tanggal_transaksi,1,7) = ?", id, bulan).
//         Scan(&result)

//     c.JSON(http.StatusOK, result)
// }
