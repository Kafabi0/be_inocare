package controllers

import (
    "BE2/config"
    "BE2/models"
    "BE2/utils"
    "github.com/gin-gonic/gin"
    "net/http"
)

// Daftar pasien baru
func RegisterPatient(c *gin.Context) {
    var input models.Patient
    if err := c.ShouldBindJSON(&input); err != nil {
        utils.RespondError(c, http.StatusBadRequest, "Invalid input")
        return
    }

    patient := models.Patient{
        Name:            input.Name,
        TempatLahir:     input.TempatLahir,
        BirthDate:       input.BirthDate,
        JenisKelamin:    input.JenisKelamin,
        JenisIdentitas:  input.JenisIdentitas,
        NIK:             input.NIK,
        Agama:           input.Agama,
        Pekerjaan:       input.Pekerjaan,
        GolonganDarah:   input.GolonganDarah,
        Rhesus:          input.Rhesus,
        Suku:            input.Suku,
        Bahasa:          input.Bahasa,
        StatusNikah:     input.StatusNikah,
        Pendidikan:      input.Pendidikan,
        NamaAyah:        input.NamaAyah,
        NamaIbu:         input.NamaIbu,
        Kewarganegaraan: input.Kewarganegaraan,
        Negara:          input.Negara,

        Provinsi:   input.Provinsi,
        Kabupaten:  input.Kabupaten,
        Kecamatan:  input.Kecamatan,
        Desa:       input.Desa,
        Address:    input.Address,
        KodePos:    input.KodePos,
        Phone:      input.Phone,

        WaktuDaftar: input.WaktuDaftar,

        Keluarga:        input.Keluarga,
        PenanggungJawab: input.PenanggungJawab,

        Verified:  false,
        MedicalID: nil,
    }

    if err := config.DB.Create(&patient).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to register patient")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "message": "Patient registered successfully, waiting for verification",
        "data":    patient,
    })
}

// Ambil daftar pasien
func GetPatients(c *gin.Context) {
    var patients []models.Patient
    if err := config.DB.Find(&patients).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to fetch patients")
        return
    }
    utils.RespondJSON(c, http.StatusOK, gin.H{
        "data": patients,
    })
}

// Verifikasi pasien
// Verifikasi pasien
func VerifyPatient(c *gin.Context) {
    id := c.Param("id")
    var patient models.Patient

    if err := config.DB.First(&patient, id).Error; err != nil {
        utils.RespondError(c, http.StatusNotFound, "Patient not found")
        return
    }

    if patient.Verified {
        utils.RespondError(c, http.StatusBadRequest, "Patient already verified")
        return
    }

    // Generate Medical ID unik
    medicalID, err := utils.GenerateMedicalID()
    if err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to generate Medical ID")
        return
    }

    patient.Verified = true
    patient.MedicalID = &medicalID 
    if err := config.DB.Save(&patient).Error; err != nil {
        utils.RespondError(c, http.StatusInternalServerError, "Failed to verify patient")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "message": "Patient verified successfully",
        "data":    patient,
    })
}


// Cek status pasien (untuk pasien sendiri)
func GetPatientStatus(c *gin.Context) {
    id := c.Param("id")
    var patient models.Patient

    if err := config.DB.First(&patient, id).Error; err != nil {
        utils.RespondError(c, http.StatusNotFound, "Patient not found")
        return
    }

    utils.RespondJSON(c, http.StatusOK, gin.H{
        "data": gin.H{
            "name":             patient.Name,
            "nik":              patient.NIK,
            "phone":            patient.Phone,
            "address":          patient.Address,
            "birth_date":       patient.BirthDate,
            "verified":         patient.Verified,
            "medical_id":       patient.MedicalID,
            "keluarga":         patient.Keluarga,
            "penanggung_jawab": patient.PenanggungJawab,
        },
    })
}
