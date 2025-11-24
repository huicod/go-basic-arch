package token

import (
	"errors"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// AccessTokenClaims 定义 Access Token 的载荷
type AccessTokenClaims struct {
	UserID   int    `json:"user_id"`
	UserUUID string `json:"user_uuid"`
	UserName string `json:"user_name"`
	jwt.RegisteredClaims
}

// RefreshTokenClaims 定义 Refresh Token 的载荷 (更简单)
type RefreshTokenClaims struct {
	UserUUID string `json:"user_uuid"`
	jwt.RegisteredClaims
}

// GenerateAccessToken 生成 Access Token
func GenerateAccessToken(user *model.Users) (string, error) {
	claims := AccessTokenClaims{
		UserID:   int(user.Id),
		UserUUID: user.Uuid,
		UserName: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			// 遵循 lionchat config
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.AppConfig.JWT.ExpiresTime) * time.Second)),
			Issuer:    config.AppConfig.JWT.Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 遵循 lionchat config/config.dev.yaml 的字段名
	secretKey := []byte(config.AppConfig.JWT.SigningKey)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// GenerateRefreshToken 生成 Refresh Token
func GenerateRefreshToken(user *model.Users) (string, error) {
	claims := RefreshTokenClaims{
		UserUUID: user.Uuid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.AppConfig.JWT.RefreshTokenExpiresTime) * time.Second)),
			Issuer:    config.AppConfig.JWT.Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secretKey := []byte(config.AppConfig.JWT.RefreshTokenSecret)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// ParseAccessToken 解析 Access Token
func ParseAccessToken(inputToken string) (*AccessTokenClaims, error) {
	if inputToken == "" {
		return nil, errors.New("token 不能为空")
	}
	claims := &AccessTokenClaims{}
	token, err := jwt.ParseWithClaims(inputToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.AppConfig.JWT.SigningKey), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}

// ParseRefreshToken 解析 Refresh Token
func ParseRefreshToken(inputToken string) (*RefreshTokenClaims, error) {
	if inputToken == "" {
		return nil, errors.New("token 不能为空")
	}
	claims := &RefreshTokenClaims{}
	token, err := jwt.ParseWithClaims(inputToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.AppConfig.JWT.RefreshTokenSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}
