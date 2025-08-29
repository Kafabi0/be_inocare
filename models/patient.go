package models

import "gorm.io/gorm"

type Patient struct {
    ID             uint   `json:"id" gorm:"primaryKey"`
    Name           string `json:"name"`
    TempatLahir    string `json:"tempat_lahir"`
    BirthDate      string `json:"birth_date"`
    JenisKelamin   string `json:"jenis_kelamin"`
    JenisIdentitas string `json:"jenis_identitas"`
    NIK            string `json:"nik"`
    Agama          string `json:"agama"`
    Pekerjaan      string `json:"pekerjaan"`
    GolonganDarah  string `json:"golongan_darah"`
    Rhesus         string `json:"rhesus"`
    Suku           string `json:"suku"`
    Bahasa         string `json:"bahasa"`
    StatusNikah    string `json:"status_pernikahan"`
    Pendidikan     string `json:"pendidikan"`
    NamaAyah       string `json:"nama_ayah"`
    NamaIbu        string `json:"nama_ibu"`
    Kewarganegaraan string `json:"kewarganegaraan"`
    Negara         string `json:"negara"`
    
    // Alamat
    Provinsi   string `json:"provinsi"`
    Kabupaten  string `json:"kabupaten"`
    Kecamatan  string `json:"kecamatan"`
    Desa       string `json:"desa"`
    Address    string `json:"address"`
    KodePos    string `json:"kode_pos"`
    Phone      string `json:"phone"`

    // Waktu Daftar
    WaktuDaftar string `json:"waktu_daftar"`

    // Relasi Keluarga & Penanggung Jawab
    Keluarga       Keluarga       `json:"keluarga" gorm:"embedded;embeddedPrefix:keluarga_"`
    PenanggungJawab PenanggungJawab `json:"penanggung_jawab" gorm:"embedded;embeddedPrefix:pj_"`

    Verified  bool   `json:"verified" gorm:"default:false"`
MedicalID *string `json:"medical_id" gorm:"uniqueIndex"`
    gorm.Model
}

// Data Keluarga
type Keluarga struct {
    Nama     string `json:"nama"`
    NIK      string `json:"nik"`
    Pekerjaan string `json:"pekerjaan"`
    Kontak   string `json:"kontak"`
    Hubungan string `json:"hubungan"`
    Alamat   string `json:"alamat"`
}

// Data Penanggung Jawab
type PenanggungJawab struct {
    Nama     string `json:"nama"`
    Pekerjaan string `json:"pekerjaan"`
    Kontak   string `json:"kontak"`
    Hubungan string `json:"hubungan"`
    Alamat   string `json:"alamat"`
}
