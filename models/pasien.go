package models

import "gorm.io/gorm"

type Pasien struct {
    gorm.Model
    Name         string      `json:"name"`
    JenisKelamin string      `json:"jenis_kelamin"`
    NIK          string      `json:"nik"`
    Alamat       string      `json:"alamat"`
    NoTelp       string      `json:"no_telp"`
    Email        string      `json:"email"`
    Foto         string      `json:"foto"`
    TanggalLahir string      `json:"tanggal_lahir"`
    Transaksi    []Transaksi `json:"transaksi" gorm:"foreignKey:PasienID"`
}

type Transaksi struct {
    gorm.Model
    PasienID         uint   `json:"pasien_id"`
    Total            int    `json:"total"`
    TanggalTransaksi string `json:"tanggal_transaksi"` // format YYYY-MM-DD
}
