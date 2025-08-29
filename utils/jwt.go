package utils

import (
    "github.com/golang-jwt/jwt/v4"
    "time"
)

var jwtKey = []byte("SECRET_KEY") // ganti dengan secret asli

func GenerateJWT(userID uint, role string) (string, error) {
    claims := jwt.MapClaims{}
    claims["user_id"] = userID
    claims["role"] = role
    claims["exp"] = time.Now().Add(time.Hour * 24).Unix() // token berlaku 24 jam

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtKey)
}
