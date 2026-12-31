// Package utils storages utils
package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"go-mall-zero/internal/svc"
	"time"

	// "user-api/internal/config"

	"github.com/golang-jwt/jwt/v4"
)

func GetToken(ctx *svc.ServiceContext, username string, id uint) (string, error) {
	// 载荷里放过期时间和用户名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"id":       id,
		"exp":      time.Now().Add(time.Hour * 72),
	})
	secret := ctx.Config.Auth.AccessSecret
	signedToken, err := token.SignedString([]byte(secret))
	return signedToken, err
}

func GenerateAccessToken(secret string, userID int64, role string) (string, error) {
	now := time.Now()
	// 载荷里放过期时间和用户名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":   userID,
		"role": role,
		"iat":  now.Unix(),
		"exp":  now.Add(time.Hour * 1).Unix(),
	})
	signedToken, err := token.SignedString([]byte(secret))
	return signedToken, err
}

func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	// 随机数填满
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// 转化为64位16进制字符串
	return hex.EncodeToString(b), nil
}

func HashToken(refreshToken string) (string) {
	// hashed, err := bcrypt.GenerateFromPassword([]byte(refreshToken), bcrypt.DefaultCost)
	// hashedToken := string(hashed)
	// return hashedToken, err
	sum := sha256.Sum256([]byte(refreshToken))
	return hex.EncodeToString(sum[:])
}
