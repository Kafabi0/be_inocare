package utils

import (
    "BE2/config"
    "BE2/models"
    "fmt"
    "time"
)

func GenerateMedicalID() (string, error) {
    today := time.Now().Format("20060102") 

    var count int64
    if err := config.DB.Model(&models.Patient{}).
        Where("DATE(created_at) = ?", time.Now().Format("2006-01-02")).
        Count(&count).Error; err != nil {
        return "", err
    }

    seq := count + 1
    medicalID := fmt.Sprintf("RM-%s-%04d", today, seq)

    return medicalID, nil
}
