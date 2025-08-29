package models

import (
    "gorm.io/gorm"
)

type Contact struct {
    gorm.Model
    ID      uint   `json:"id" gorm:"primaryKey;autoIncrement"`
    Name    string `json:"name"`
    Email   string `json:"email"`
    Message string `json:"message"`
}
