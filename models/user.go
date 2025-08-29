package models

import "gorm.io/gorm"

type User struct {
    ID       uint   `json:"id" gorm:"primaryKey"`
    Email    string `json:"email" gorm:"uniqueIndex"`
    Password string `json:"-"` // disimpan dalam bentuk hash
    Role     string `json:"role" gorm:"default:patient"` // "patient" / "admin"
    gorm.Model
}
