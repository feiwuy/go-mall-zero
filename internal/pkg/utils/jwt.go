// Package utils storages utils
package utils

import (
	"time"
	"go-mall-zero/internal/svc"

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
