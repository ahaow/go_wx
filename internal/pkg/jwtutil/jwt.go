package jwtutil

import (
	"fmt"
	"time"

	"go_wx/config"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是项目自己的 JWT 载荷。
type Claims struct {
	UserID uint64 `json:"user_id"`
	UserNo string `json:"user_no"`
	Phone  string `json:"phone"`
	jwt.RegisteredClaims
}

// GenerateToken 根据用户信息生成登录 token。
func GenerateToken(cfg config.JwtConfig, userID uint64, userNo, phone string) (string, error) {
	now := time.Now()
	expires := now.Add(time.Duration(cfg.Expires) * time.Hour)

	claims := Claims{
		UserID: userID,
		UserNo: userNo,
		Phone:  phone,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    cfg.Issuer,
			Subject:   userNo,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Key))
}

// ParseToken 校验 token 并返回 Claims。
func ParseToken(cfg config.JwtConfig, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.Key), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	if claims.Issuer != cfg.Issuer {
		return nil, fmt.Errorf("invalid issuer")
	}

	return claims, nil
}
